package usecase

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/db1group/synergy/apps/api/internal/domain"
)

// adicionar põe o usuário no time como Colaborador, pelo caso de uso real.
func (h *harness) adicionar(gestor domain.Actor, team *domain.Team, membro domain.Actor) {
	h.t.Helper()
	if _, err := h.teams.AddMember(context.Background(), gestor, team.ID, membro.UserID, domain.TeamRoleColaborador); err != nil {
		h.t.Fatalf("adicionar: %v", err)
	}
}

func nomesDoMapa(mapa *MapaDoTime) []string {
	nomes := make([]string, 0, len(mapa.Pessoas))
	for _, pessoa := range mapa.Pessoas {
		nomes = append(nomes, pessoa.Nome)
	}
	return nomes
}

func ptr(valor string) *string { return &valor }

func TestPersonalMap_ColaboradorVeColegasDoProprioTime(t *testing.T) {
	h := newHarness(t)
	gestor := h.newUser("Gil", domain.RoleGestor)
	ana := h.newUser("Ana", domain.RoleColaborador)
	bia := h.newUser("Bia", domain.RoleColaborador)
	time := h.newTeam("Alfa", gestor)
	h.adicionar(gestor, time, ana)
	h.adicionar(gestor, time, bia)

	_, err := h.auth.UpdateMe(context.Background(), bia, UpdateMeInput{
		Name: "Bia", Hobby: "Escalada", FavoriteSong: ptr("Clube da Esquina nº 2"), FavoriteArtist: ptr("Milton Nascimento"),
	})
	requireNoError(t, err)

	mapa, err := h.mapa.ForTeam(context.Background(), ana, time.ID)
	requireNoError(t, err)

	// O gestor aparece: diferente do Radar, aqui ele também é do time.
	if got := strings.Join(nomesDoMapa(mapa), ","); got != "Ana,Bia,Gil" {
		t.Fatalf("pessoas = %s, esperava Ana,Bia,Gil", got)
	}
	bianca := mapa.Pessoas[1]
	if bianca.Hobby != "Escalada" || bianca.FavoriteSong != "Clube da Esquina nº 2" || bianca.FavoriteArtist != "Milton Nascimento" {
		t.Fatalf("dados da Bia = %+v", bianca.PersonalInfo)
	}
}

func TestPersonalMap_QuemNaoEDoTimeRecebe403(t *testing.T) {
	h := newHarness(t)
	gestor := h.newUser("Gil", domain.RoleGestor)
	estranho := h.newUser("Eva", domain.RoleGestor)
	time := h.newTeam("Alfa", gestor)

	_, err := h.mapa.ForTeam(context.Background(), estranho, time.ID)
	requireCode(t, err, domain.CodeForbidden)
}

func TestPersonalMap_AdminVeQualquerTime(t *testing.T) {
	h := newHarness(t)
	admin := h.newUser("Root", domain.RoleAdmin)
	gestor := h.newUser("Gil", domain.RoleGestor)
	time := h.newTeam("Alfa", gestor)

	mapa, err := h.mapa.ForTeam(context.Background(), admin, time.ID)
	requireNoError(t, err)
	if len(mapa.Pessoas) != 1 || mapa.Pessoas[0].Nome != "Gil" {
		t.Fatalf("pessoas = %v", nomesDoMapa(mapa))
	}
}

func TestPersonalMap_TimeInexistente(t *testing.T) {
	h := newHarness(t)
	ana := h.newUser("Ana", domain.RoleColaborador)

	_, err := h.mapa.ForTeam(context.Background(), ana, uuid.New())
	requireCode(t, err, domain.CodeNotFound)
}

func TestPersonalMap_InativoFicaDeFora(t *testing.T) {
	h := newHarness(t)
	gestor := h.newUser("Gil", domain.RoleGestor)
	ana := h.newUser("Ana", domain.RoleColaborador)
	time := h.newTeam("Alfa", gestor)
	h.adicionar(gestor, time, ana)
	h.store.users[ana.UserID].Status = domain.UserStatusInactive

	mapa, err := h.mapa.ForTeam(context.Background(), gestor, time.ID)
	requireNoError(t, err)
	if got := strings.Join(nomesDoMapa(mapa), ","); got != "Gil" {
		t.Fatalf("pessoas = %s, esperava só Gil", got)
	}
}

func TestPersonalMap_TimeArquivado(t *testing.T) {
	h := newHarness(t)
	gestor := h.newUser("Gil", domain.RoleGestor)
	ativo := h.newTeam("Alfa", gestor)
	arquivado := h.newTeam("Beta", gestor)
	h.store.teams[arquivado.ID].Status = domain.TeamStatusArchived

	_, err := h.mapa.ForTeam(context.Background(), gestor, arquivado.ID)
	requireCode(t, err, domain.CodeConflict)

	mapa, err := h.mapa.ForAllMyTeams(context.Background(), gestor)
	requireNoError(t, err)
	if len(mapa.Times) != 1 || mapa.Times[0].ID != ativo.ID {
		t.Fatalf("times = %+v, esperava só o ativo", mapa.Times)
	}
}

func TestPersonalMap_ConsolidadoMostraCadaPessoaUmaVez(t *testing.T) {
	h := newHarness(t)
	gil := h.newUser("Gil", domain.RoleGestor)
	hugo := h.newUser("Hugo", domain.RoleGestor)
	ana := h.newUser("Ana", domain.RoleColaborador)
	caio := h.newUser("Caio", domain.RoleColaborador)
	alfa := h.newTeam("Alfa", gil)
	beta := h.newTeam("Beta", hugo)
	h.adicionar(gil, alfa, ana)
	h.adicionar(hugo, beta, ana)
	h.adicionar(hugo, beta, caio)

	mapa, err := h.mapa.ForAllMyTeams(context.Background(), ana)
	requireNoError(t, err)

	if got := strings.Join(nomesDoMapa(mapa), ","); got != "Ana,Caio,Gil,Hugo" {
		t.Fatalf("pessoas = %s", got)
	}
	if len(mapa.Pessoas[0].Times) != 2 {
		t.Fatalf("Ana deveria constar nos dois times, veio em %d", len(mapa.Pessoas[0].Times))
	}

	// Caio não divide time com Gil: o consolidado do Caio não pode trazer o Alfa.
	doCaio, err := h.mapa.ForAllMyTeams(context.Background(), caio)
	requireNoError(t, err)
	if got := strings.Join(nomesDoMapa(doCaio), ","); got != "Ana,Caio,Hugo" {
		t.Fatalf("pessoas do Caio = %s", got)
	}
}

func TestPersonalMap_SemTime(t *testing.T) {
	h := newHarness(t)
	ana := h.newUser("Ana", domain.RoleColaborador)

	mapa, err := h.mapa.ForAllMyTeams(context.Background(), ana)
	requireNoError(t, err)
	if len(mapa.Times) != 0 || len(mapa.Pessoas) != 0 {
		t.Fatalf("esperava mapa vazio, veio %+v", mapa)
	}
}

func TestUpdateMe_MusicaEBanda(t *testing.T) {
	h := newHarness(t)
	ana := h.newUser("Ana", domain.RoleColaborador)

	out, err := h.auth.UpdateMe(context.Background(), ana, UpdateMeInput{
		Name: "Ana", FavoriteSong: ptr("  Asa Branca  "), FavoriteArtist: ptr("Luiz Gonzaga"),
	})
	requireNoError(t, err)
	if out.Profile.FavoriteSong != "Asa Branca" || out.Profile.FavoriteArtist != "Luiz Gonzaga" {
		t.Fatalf("perfil = %+v", out.Profile)
	}

	// Cliente que não envia os campos novos não apaga o que foi gravado.
	out, err = h.auth.UpdateMe(context.Background(), ana, UpdateMeInput{Name: "Ana", Hobby: "Forró"})
	requireNoError(t, err)
	if out.Profile.FavoriteSong != "Asa Branca" || out.Profile.Hobby != "Forró" {
		t.Fatalf("campos ausentes deveriam ser mantidos: %+v", out.Profile)
	}

	// String vazia limpa.
	out, err = h.auth.UpdateMe(context.Background(), ana, UpdateMeInput{Name: "Ana", FavoriteSong: ptr("")})
	requireNoError(t, err)
	if out.Profile.FavoriteSong != "" || out.Profile.FavoriteArtist != "Luiz Gonzaga" {
		t.Fatalf("esperava só a música limpa: %+v", out.Profile)
	}
}

func TestUpdateMe_MusicaLonga(t *testing.T) {
	h := newHarness(t)
	ana := h.newUser("Ana", domain.RoleColaborador)

	_, err := h.auth.UpdateMe(context.Background(), ana, UpdateMeInput{
		Name: "Ana", FavoriteArtist: ptr(strings.Repeat("á", 121)),
	})
	requireCode(t, err, domain.CodeValidation)

	// 120 com acento cabe: o limite é em caracteres, não em bytes.
	_, err = h.auth.UpdateMe(context.Background(), ana, UpdateMeInput{
		Name: "Ana", FavoriteArtist: ptr(strings.Repeat("á", 120)),
	})
	requireNoError(t, err)
}
