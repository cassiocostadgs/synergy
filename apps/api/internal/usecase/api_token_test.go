package usecase

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/db1group/synergy/apps/api/internal/domain"
)

// gerarToken cria um token com a validade padrão e devolve o resultado.
func (h *harness) gerarToken(actor domain.Actor, nome string, agora time.Time) *TokenCriado {
	h.t.Helper()
	criado, err := h.apiTokens.Create(context.Background(), actor, CreateApiTokenInput{Nome: nome}, agora)
	if err != nil {
		h.t.Fatalf("gerarToken(%q): %v", nome, err)
	}
	return criado
}

func TestApiToken_GestorGeraTokenGuardandoSoOHash(t *testing.T) {
	h := newHarness(t)
	gestor := h.newUser("Gestora", domain.RoleGestor)
	agora := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)

	criado := h.gerarToken(gestor, "  IA do time  ", agora)

	if !strings.HasPrefix(criado.Segredo, domain.PrefixoDoTokenDeAPI) {
		t.Fatalf("o segredo deveria começar com %q: %q", domain.PrefixoDoTokenDeAPI, criado.Segredo)
	}
	guardado := h.store.apiTokens[criado.Token.ID]
	if guardado == nil {
		t.Fatal("o token deveria estar persistido")
	}
	if string(guardado.Hash) == criado.Segredo {
		t.Fatal("o segredo não pode ser guardado em claro")
	}
	if guardado.Name != "IA do time" {
		t.Fatalf("nome deveria vir sem espaços nas pontas: %q", guardado.Name)
	}
	if guardado.Prefix != criado.Segredo[:domain.TamanhoPrefixoVisivel] {
		t.Fatalf("prefixo visível inesperado: %q", guardado.Prefix)
	}
	if want := agora.AddDate(0, 0, domain.ValidadePadraoDias); !guardado.ExpiresAt.Equal(want) {
		t.Fatalf("validade padrão: esperava %v, veio %v", want, guardado.ExpiresAt)
	}
}

func TestApiToken_AdminTambemGera(t *testing.T) {
	h := newHarness(t)
	admin := h.newUser("Admin", domain.RoleAdmin)

	h.gerarToken(admin, "Relatórios", time.Now())
}

func TestApiToken_ColaboradorNaoGeraNemLista(t *testing.T) {
	h := newHarness(t)
	colab := h.newUser("Colab", domain.RoleColaborador)

	_, err := h.apiTokens.Create(context.Background(), colab, CreateApiTokenInput{Nome: "x"}, time.Now())
	requireCode(t, err, domain.CodeForbidden)

	_, err = h.apiTokens.List(context.Background(), colab)
	requireCode(t, err, domain.CodeForbidden)
}

func TestApiToken_ValidaNomeEValidade(t *testing.T) {
	h := newHarness(t)
	gestor := h.newUser("Gestora", domain.RoleGestor)
	ctx := context.Background()

	casos := []CreateApiTokenInput{
		{Nome: "   "},
		{Nome: strings.Repeat("a", domain.MaxRunasNomeDeToken+1)},
		{Nome: "ok", ValidadeDias: 45},
		{Nome: "ok", ValidadeDias: -1},
	}
	for _, caso := range casos {
		_, err := h.apiTokens.Create(ctx, gestor, caso, time.Now())
		requireCode(t, err, domain.CodeValidation)
	}

	for _, dias := range domain.ValidadesPermitidas {
		agora := time.Now()
		criado, err := h.apiTokens.Create(ctx, gestor, CreateApiTokenInput{Nome: "ok", ValidadeDias: dias}, agora)
		requireNoError(t, err)
		if want := agora.AddDate(0, 0, dias); !criado.Token.ExpiresAt.Equal(want) {
			t.Fatalf("validade de %d dias: esperava %v, veio %v", dias, want, criado.Token.ExpiresAt)
		}
	}
}

func TestApiToken_LimiteDeAtivosLiberaAoRevogar(t *testing.T) {
	h := newHarness(t)
	gestor := h.newUser("Gestora", domain.RoleGestor)
	ctx := context.Background()
	agora := time.Now()

	var primeiro *TokenCriado
	for i := 0; i < domain.MaxTokensAtivos; i++ {
		criado := h.gerarToken(gestor, "token", agora)
		if primeiro == nil {
			primeiro = criado
		}
	}

	_, err := h.apiTokens.Create(ctx, gestor, CreateApiTokenInput{Nome: "sobrando"}, agora)
	requireCode(t, err, domain.CodeConflict)

	requireNoError(t, h.apiTokens.Revoke(ctx, gestor, primeiro.Token.ID, agora))
	h.gerarToken(gestor, "agora cabe", agora)
}

func TestApiToken_ExpiradoNaoContaNoLimite(t *testing.T) {
	h := newHarness(t)
	gestor := h.newUser("Gestora", domain.RoleGestor)
	antes := time.Now().AddDate(0, 0, -365)

	for i := 0; i < domain.MaxTokensAtivos; i++ {
		h.gerarToken(gestor, "antigo", antes)
	}

	h.gerarToken(gestor, "novo", time.Now())
}

func TestApiToken_AutenticaComPapelLidoDoBanco(t *testing.T) {
	h := newHarness(t)
	gestor := h.newUser("Gestora", domain.RoleGestor)
	criado := h.gerarToken(gestor, "IA", time.Now())

	usadoEm := time.Now().Add(time.Hour)
	actor, err := h.apiTokens.Authenticate(context.Background(), criado.Segredo, usadoEm)
	requireNoError(t, err)

	if actor.UserID != gestor.UserID || actor.Role != domain.RoleGestor {
		t.Fatalf("ator inesperado: %+v", actor)
	}
	if ultimo := h.store.apiTokens[criado.Token.ID].LastUsedAt; ultimo == nil || !ultimo.Equal(usadoEm) {
		t.Fatalf("o último uso deveria ser registrado: %v", ultimo)
	}
}

func TestApiToken_RecusaTokenInvalidoRevogadoOuExpirado(t *testing.T) {
	h := newHarness(t)
	gestor := h.newUser("Gestora", domain.RoleGestor)
	ctx := context.Background()
	agora := time.Now()

	_, err := h.apiTokens.Authenticate(ctx, domain.PrefixoDoTokenDeAPI+"inexistente", agora)
	requireCode(t, err, domain.CodeUnauthorized)

	_, err = h.apiTokens.Authenticate(ctx, "sem-prefixo", agora)
	requireCode(t, err, domain.CodeUnauthorized)

	revogado := h.gerarToken(gestor, "revogado", agora)
	requireNoError(t, h.apiTokens.Revoke(ctx, gestor, revogado.Token.ID, agora))
	_, err = h.apiTokens.Authenticate(ctx, revogado.Segredo, agora)
	requireCode(t, err, domain.CodeUnauthorized)

	expirado := h.gerarToken(gestor, "expirado", agora)
	_, err = h.apiTokens.Authenticate(ctx, expirado.Segredo, expirado.Token.ExpiresAt.Add(time.Second))
	requireCode(t, err, domain.CodeUnauthorized)
}

func TestApiToken_InativadoOuRebaixadoPerdeOAcesso(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()

	inativada := h.newUser("Inativada", domain.RoleGestor)
	tokenInativada := h.gerarToken(inativada, "IA", time.Now())
	h.store.users[inativada.UserID].Status = domain.UserStatusInactive

	_, err := h.apiTokens.Authenticate(ctx, tokenInativada.Segredo, time.Now())
	requireCode(t, err, domain.CodeForbidden)

	rebaixada := h.newUser("Rebaixada", domain.RoleGestor)
	tokenRebaixada := h.gerarToken(rebaixada, "IA", time.Now())
	h.store.users[rebaixada.UserID].Role = domain.RoleColaborador

	_, err = h.apiTokens.Authenticate(ctx, tokenRebaixada.Segredo, time.Now())
	requireCode(t, err, domain.CodeForbidden)
}

func TestApiToken_NinguemRevogaTokenAlheio(t *testing.T) {
	h := newHarness(t)
	dona := h.newUser("Dona", domain.RoleGestor)
	outra := h.newUser("Outra", domain.RoleAdmin)
	criado := h.gerarToken(dona, "IA", time.Now())

	err := h.apiTokens.Revoke(context.Background(), outra, criado.Token.ID, time.Now())
	requireCode(t, err, domain.CodeNotFound)

	if h.store.apiTokens[criado.Token.ID].RevokedAt != nil {
		t.Fatal("o token da dona não poderia ter sido revogado")
	}
}

func TestApiToken_ListaSoOsNaoRevogadosDaPropriaPessoa(t *testing.T) {
	h := newHarness(t)
	gestor := h.newUser("Gestora", domain.RoleGestor)
	outra := h.newUser("Outra", domain.RoleGestor)
	ctx := context.Background()

	fica := h.gerarToken(gestor, "fica", time.Now())
	sai := h.gerarToken(gestor, "sai", time.Now())
	h.gerarToken(outra, "alheio", time.Now())
	requireNoError(t, h.apiTokens.Revoke(ctx, gestor, sai.Token.ID, time.Now()))

	tokens, err := h.apiTokens.List(ctx, gestor)
	requireNoError(t, err)
	if len(tokens) != 1 || tokens[0].ID != fica.Token.ID {
		t.Fatalf("esperava só o token %q, veio %+v", fica.Token.Name, tokens)
	}
}
