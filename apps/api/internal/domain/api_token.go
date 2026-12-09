package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Tokens de API para exportação (PRD seção 3.5).
//
// Um token não tem permissões próprias: ele identifica quem o gerou, e cada
// chamada é autorizada com o papel e os times que essa pessoa tem NAQUELE
// momento. Rebaixar, inativar ou tirar alguém da gestão de um time vale para o
// token na hora, sem precisar revogá-lo.

const (
	// MaxTokensAtivos por pessoa: o bastante para algumas integrações, pouco
	// para virar um acúmulo de credenciais esquecidas.
	MaxTokensAtivos       = 5
	MaxRunasNomeDeToken   = 60
	ValidadePadraoDias    = 90
	PrefixoDoTokenDeAPI   = "syn_"
	TamanhoPrefixoVisivel = 12
)

// ValidadesPermitidas são as durações oferecidas, em dias. Não há token sem
// validade: uma credencial esquecida precisa morrer sozinha.
var ValidadesPermitidas = []int{30, 90, 180}

// ApiToken é um token de API, sem o segredo — só o hash fica guardado.
type ApiToken struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	Name       string
	Prefix     string
	Hash       []byte
	CreatedAt  time.Time
	ExpiresAt  time.Time
	LastUsedAt *time.Time
	RevokedAt  *time.Time
}

// Revogado indica se a pessoa desligou o token.
func (t ApiToken) Revogado() bool {
	return t.RevokedAt != nil
}

// Expirado indica se a validade passou.
func (t ApiToken) Expirado(agora time.Time) bool {
	return !agora.Before(t.ExpiresAt)
}

// Ativo indica se o token ainda autentica.
func (t ApiToken) Ativo(agora time.Time) bool {
	return !t.Revogado() && !t.Expirado(agora)
}

// ApiTokenRepository abstrai a persistência dos tokens.
type ApiTokenRepository interface {
	Create(ctx context.Context, token *ApiToken) error
	// ListByUser devolve os tokens não revogados da pessoa, do mais novo ao
	// mais antigo (expirados incluídos, para ela ver que venceram).
	ListByUser(ctx context.Context, userID uuid.UUID) ([]ApiToken, error)
	// FindByHash devolve o token com este hash, revogado ou não; NotFound se
	// não existir.
	FindByHash(ctx context.Context, hash []byte) (*ApiToken, error)
	// Revoke marca o token como revogado, desde que seja da pessoa; NotFound
	// se não for dela ou já estiver revogado.
	Revoke(ctx context.Context, userID, tokenID uuid.UUID, agora time.Time) error
	// TouchLastUsed registra o último uso.
	TouchLastUsed(ctx context.Context, tokenID uuid.UUID, agora time.Time) error
}
