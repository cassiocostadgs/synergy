package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/db1group/synergy/apps/api/internal/domain"
)

func idsDosTimesExportados(times []TimeExportado) map[uuid.UUID]TimeExportado {
	porID := map[uuid.UUID]TimeExportado{}
	for _, item := range times {
		porID[item.Time.ID] = item
	}
	return porID
}

func TestExport_TimesSaoOsQueOGestorGere(t *testing.T) {
	h := newHarness(t)
	gestora := h.newUser("Gestora", domain.RoleGestor)
	outro := h.newUser("Outro", domain.RoleGestor)
	colab := h.newUser("Colab", domain.RoleColaborador)

	meu := h.newTeam("Meu", gestora)
	h.adicionar(gestora, meu, colab)
	alheio := h.newTeam("Alheio", outro)
	// Ser Colaboradora num time não dá direito de exportá-lo.
	h.adicionar(outro, alheio, gestora)

	times, err := h.export.Teams(context.Background(), gestora)
	requireNoError(t, err)

	porID := idsDosTimesExportados(times)
	if len(porID) != 1 {
		t.Fatalf("esperava só o time gerido, veio %d times", len(porID))
	}
	item, ok := porID[meu.ID]
	if !ok {
		t.Fatal("o time gerido deveria estar na lista")
	}
	if item.MeuPapel != domain.TeamRoleGestorPrincipal || item.Membros != 2 {
		t.Fatalf("papel ou contagem inesperados: %+v", item)
	}
}

func TestExport_AdminVeTodosOsAtivos(t *testing.T) {
	h := newHarness(t)
	admin := h.newUser("Admin", domain.RoleAdmin)
	gestora := h.newUser("Gestora", domain.RoleGestor)
	um := h.newTeam("Um", gestora)
	dois := h.newTeam("Dois", gestora)
	_, err := h.teams.Archive(context.Background(), gestora, dois.ID)
	requireNoError(t, err)

	times, err := h.export.Teams(context.Background(), admin)
	requireNoError(t, err)

	porID := idsDosTimesExportados(times)
	if _, ok := porID[um.ID]; !ok || len(porID) != 1 {
		t.Fatalf("o Admin deveria ver só o time ativo, veio %+v", times)
	}
}

func TestExport_ColaboradorNaoExporta(t *testing.T) {
	h := newHarness(t)
	gestora := h.newUser("Gestora", domain.RoleGestor)
	colab := h.newUser("Colab", domain.RoleColaborador)
	team := h.newTeam("Time", gestora)
	h.adicionar(gestora, team, colab)

	_, err := h.export.Teams(context.Background(), colab)
	requireCode(t, err, domain.CodeForbidden)

	_, _, err = h.export.People(context.Background(), colab, team.ID, time.Now())
	requireCode(t, err, domain.CodeForbidden)
}

func TestExport_PessoasTrazemPerfilEOsTresMotivadoresPrincipais(t *testing.T) {
	h := newHarness(t)
	gestora := h.newUser("Gestora", domain.RoleGestor)
	ana := h.newUser("Ana", domain.RoleColaborador)
	bruno := h.newUser("Bruno", domain.RoleColaborador)
	team := h.newTeam("Time", gestora)
	h.adicionar(gestora, team, ana)
	h.adicionar(gestora, team, bruno)

	h.store.users[ana.UserID].MicrosoftOID = "oid-da-ana"
	perfil := h.store.profiles[ana.UserID]
	perfil.Hobby = "Escalada"
	perfil.FavoriteSong = "Aquarela"
	perfil.FavoriteArtist = "Toquinho"

	agora := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	h.store.motivators[ana.UserID] = &domain.MotivatorRanking{
		Ordem:     append([]domain.Motivator{}, domain.MotivatorsCanonicos...),
		UpdatedAt: agora.AddDate(0, 0, -10),
	}

	_, pessoas, err := h.export.People(context.Background(), gestora, team.ID, agora)
	requireNoError(t, err)

	if len(pessoas) != 3 {
		t.Fatalf("esperava as 3 pessoas do time (gestora incluída), veio %d", len(pessoas))
	}
	if pessoas[0].User.Name != "Ana" || pessoas[1].User.Name != "Bruno" || pessoas[2].User.Name != "Gestora" {
		t.Fatalf("pessoas deveriam vir em ordem alfabética: %s, %s, %s",
			pessoas[0].User.Name, pessoas[1].User.Name, pessoas[2].User.Name)
	}

	anaExportada := pessoas[0]
	if anaExportada.User.PasswordHash != "" || anaExportada.User.MicrosoftOID != "" {
		t.Fatal("credenciais nunca podem sair na exportação")
	}
	if anaExportada.Hobby != "Escalada" || anaExportada.FavoriteSong != "Aquarela" || anaExportada.FavoriteArtist != "Toquinho" {
		t.Fatalf("Personal Map incompleto: %+v", anaExportada.PersonalInfo)
	}
	if anaExportada.PapelNoTime != domain.TeamRoleColaborador {
		t.Fatalf("papel no time inesperado: %s", anaExportada.PapelNoTime)
	}

	motivadores := anaExportada.Motivadores
	if !motivadores.Respondeu || motivadores.DiasDesdeResposta != 10 {
		t.Fatalf("resposta do Moving Motivators inesperada: %+v", motivadores)
	}
	if len(motivadores.Principais) != TopMotivadores {
		t.Fatalf("esperava %d motivadores, veio %d", TopMotivadores, len(motivadores.Principais))
	}
	for indice, principal := range motivadores.Principais {
		if principal.Posicao != indice+1 || principal.Motivador != domain.MotivatorsCanonicos[indice] {
			t.Fatalf("motivador %d fora de ordem: %+v", indice, principal)
		}
		if principal.Nome == "" || principal.Descricao == "" {
			t.Fatalf("motivador %s sem nome ou descrição", principal.Motivador)
		}
	}

	brunoExportado := pessoas[1]
	if brunoExportado.Motivadores.Respondeu || len(brunoExportado.Motivadores.Principais) != 0 {
		t.Fatalf("quem não respondeu sai sem motivadores: %+v", brunoExportado.Motivadores)
	}
}

func TestExport_InativoSaiComASituacao(t *testing.T) {
	h := newHarness(t)
	gestora := h.newUser("Gestora", domain.RoleGestor)
	colab := h.newUser("Colab", domain.RoleColaborador)
	team := h.newTeam("Time", gestora)
	h.adicionar(gestora, team, colab)
	h.store.users[colab.UserID].Status = domain.UserStatusInactive

	_, pessoas, err := h.export.People(context.Background(), gestora, team.ID, time.Now())
	requireNoError(t, err)

	for _, pessoa := range pessoas {
		if pessoa.User.ID == colab.UserID {
			if pessoa.User.Status != domain.UserStatusInactive {
				t.Fatalf("situação deveria ser INACTIVE, veio %s", pessoa.User.Status)
			}
			return
		}
	}
	t.Fatal("o membro inativo deveria aparecer na exportação")
}

func TestExport_PessoasExigemGerirOTime(t *testing.T) {
	h := newHarness(t)
	gestora := h.newUser("Gestora", domain.RoleGestor)
	outro := h.newUser("Outro", domain.RoleGestor)
	ctx := context.Background()

	alheio := h.newTeam("Alheio", outro)
	_, _, err := h.export.People(ctx, gestora, alheio.ID, time.Now())
	requireCode(t, err, domain.CodeForbidden)

	h.adicionar(outro, alheio, gestora)
	_, _, err = h.export.People(ctx, gestora, alheio.ID, time.Now())
	requireCode(t, err, domain.CodeForbidden)

	_, _, err = h.export.People(ctx, gestora, uuid.New(), time.Now())
	requireCode(t, err, domain.CodeNotFound)
}

func TestExport_AdminExportaQualquerTimeAtivo(t *testing.T) {
	h := newHarness(t)
	admin := h.newUser("Admin", domain.RoleAdmin)
	gestora := h.newUser("Gestora", domain.RoleGestor)
	team := h.newTeam("Time", gestora)

	devolvido, pessoas, err := h.export.People(context.Background(), admin, team.ID, time.Now())
	requireNoError(t, err)
	if devolvido.ID != team.ID || len(pessoas) != 1 {
		t.Fatalf("esperava o time com a gestora, veio %+v / %d pessoas", devolvido, len(pessoas))
	}
}

func TestExport_TimeArquivadoDevolveConflito(t *testing.T) {
	h := newHarness(t)
	gestora := h.newUser("Gestora", domain.RoleGestor)
	team := h.newTeam("Time", gestora)
	_, err := h.teams.Archive(context.Background(), gestora, team.ID)
	requireNoError(t, err)

	_, _, err = h.export.People(context.Background(), gestora, team.ID, time.Now())
	requireCode(t, err, domain.CodeConflict)
}
