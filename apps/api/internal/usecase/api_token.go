package usecase

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/db1group/synergy/apps/api/internal/domain"
)

// APITokenGenerator gera o segredo e calcula o hash (implementado em
// internal/auth). O caso de uso não conhece o algoritmo.
type APITokenGenerator interface {
	Generate() (token string, hash []byte, err error)
	Hash(token string) []byte
}

// ApiTokenUseCase cobre a gestão e a autenticação dos tokens de API (PRD
// seção 3.5).
type ApiTokenUseCase struct {
	tokens    domain.ApiTokenRepository
	users     domain.UserRepository
	generator APITokenGenerator
}

func NewApiTokenUseCase(
	tokens domain.ApiTokenRepository,
	users domain.UserRepository,
	generator APITokenGenerator,
) *ApiTokenUseCase {
	return &ApiTokenUseCase{tokens: tokens, users: users, generator: generator}
}

// podeTerToken: a exportação é uma visão de gestão, como o Radar.
func podeTerToken(role domain.Role) bool {
	return role == domain.RoleAdmin || role == domain.RoleGestor
}

// CreateApiTokenInput descreve um token novo. ValidadeDias zero usa o padrão.
type CreateApiTokenInput struct {
	Nome         string
	ValidadeDias int
}

// TokenCriado traz o token em texto — a ÚNICA vez em que ele existe fora de
// quem o recebeu.
type TokenCriado struct {
	Token   domain.ApiToken
	Segredo string
}

func (uc *ApiTokenUseCase) Create(
	ctx context.Context,
	actor domain.Actor,
	input CreateApiTokenInput,
	agora time.Time,
) (*TokenCriado, error) {
	if !podeTerToken(actor.Role) {
		return nil, domain.Forbidden("tokens de API são exclusivos de Gestor e Admin")
	}

	nome := strings.TrimSpace(input.Nome)
	switch {
	case nome == "":
		return nil, domain.Validation("dê um nome ao token, para reconhecê-lo depois")
	case len([]rune(nome)) > domain.MaxRunasNomeDeToken:
		return nil, domain.Validation("o nome deve ter até %d caracteres", domain.MaxRunasNomeDeToken)
	}

	dias := input.ValidadeDias
	if dias == 0 {
		dias = domain.ValidadePadraoDias
	}
	if !slices.Contains(domain.ValidadesPermitidas, dias) {
		return nil, domain.Validation("validade inválida: use 30, 90 ou 180 dias")
	}

	existentes, err := uc.tokens.ListByUser(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	ativos := 0
	for _, token := range existentes {
		if token.Ativo(agora) {
			ativos++
		}
	}
	if ativos >= domain.MaxTokensAtivos {
		return nil, domain.Conflict(
			"você já tem %d tokens ativos; revogue um que não use mais antes de gerar outro",
			domain.MaxTokensAtivos,
		)
	}

	segredo, hash, err := uc.generator.Generate()
	if err != nil {
		return nil, err
	}

	token := domain.ApiToken{
		ID:        uuid.New(),
		UserID:    actor.UserID,
		Name:      nome,
		Prefix:    segredo[:domain.TamanhoPrefixoVisivel],
		Hash:      hash,
		ExpiresAt: agora.AddDate(0, 0, dias),
	}
	if err := uc.tokens.Create(ctx, &token); err != nil {
		return nil, err
	}
	return &TokenCriado{Token: token, Segredo: segredo}, nil
}

// List devolve os tokens não revogados da pessoa.
func (uc *ApiTokenUseCase) List(ctx context.Context, actor domain.Actor) ([]domain.ApiToken, error) {
	if !podeTerToken(actor.Role) {
		return nil, domain.Forbidden("tokens de API são exclusivos de Gestor e Admin")
	}
	return uc.tokens.ListByUser(ctx, actor.UserID)
}

// Revoke desliga um token da própria pessoa. Ninguém revoga token alheio por
// aqui — nem o Admin: inativar o usuário já derruba todos os tokens dele.
func (uc *ApiTokenUseCase) Revoke(ctx context.Context, actor domain.Actor, tokenID uuid.UUID, agora time.Time) error {
	if err := uc.tokens.Revoke(ctx, actor.UserID, tokenID, agora); err != nil {
		if domain.IsNotFound(err) {
			return domain.NotFound("token não encontrado")
		}
		return err
	}
	return nil
}

// Authenticate troca um token de API pelo ator que ele representa.
//
// O papel vem do banco, não do token: quem foi rebaixado a Colaborador perde a
// exportação na hora, e quem foi inativado perde o acesso inteiro — as mesmas
// regras da sessão do navegador.
func (uc *ApiTokenUseCase) Authenticate(ctx context.Context, segredo string, agora time.Time) (domain.Actor, error) {
	// Mensagem única para inexistente, revogado e expirado: quem testa tokens
	// ao acaso não aprende nada com a resposta.
	invalido := domain.Unauthorized("token de API inválido, revogado ou expirado")

	if !strings.HasPrefix(segredo, domain.PrefixoDoTokenDeAPI) {
		return domain.Actor{}, invalido
	}
	token, err := uc.tokens.FindByHash(ctx, uc.generator.Hash(segredo))
	if err != nil {
		if domain.IsNotFound(err) {
			return domain.Actor{}, invalido
		}
		return domain.Actor{}, err
	}
	if !token.Ativo(agora) {
		return domain.Actor{}, invalido
	}

	user, err := uc.users.FindByID(ctx, token.UserID)
	if err != nil {
		if domain.IsNotFound(err) {
			return domain.Actor{}, invalido
		}
		return domain.Actor{}, err
	}
	if !user.IsActive() {
		return domain.Actor{}, domain.Forbidden("este acesso foi inativado; procure um administrador")
	}
	if !podeTerToken(user.Role) {
		return domain.Actor{}, domain.Forbidden("tokens de API são exclusivos de Gestor e Admin")
	}

	// Falhar ao registrar o uso não deve negar um acesso legítimo.
	_ = uc.tokens.TouchLastUsed(ctx, token.ID, agora)

	return domain.Actor{UserID: user.ID, Role: user.Role}, nil
}
