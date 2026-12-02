package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/db1group/synergy/apps/api/internal/domain"
)

var agoraDeTeste = time.Date(2026, 12, 2, 15, 0, 0, 0, time.UTC)

func (h *harness) novaChave(gestor domain.Actor, times ...*domain.Team) *domain.BracketSession {
	h.t.Helper()
	ids := make([]uuid.UUID, 0, len(times))
	for _, time := range times {
		ids = append(ids, time.ID)
	}
	session, err := h.brackets.Create(context.Background(), gestor, CreateBracketInput{
		Tema: "Melhor filme", Opcoes: []string{"Matrix", "Bacurau", "Alien", "Up"}, TeamIDs: ids,
	})
	if err != nil {
		h.t.Fatalf("novaChave: %v", err)
	}
	return session
}

// jogarAteOFim decide a chave de 4 sempre pelo lado A.
func (h *harness) jogarAteOFim(gestor domain.Actor, session *domain.BracketSession) *domain.BracketSession {
	h.t.Helper()
	escolhas := map[string]string{"r0-p0": session.Opcoes[0], "r0-p1": session.Opcoes[2], "r1-p0": session.Opcoes[0]}
	final, err := h.brackets.SaveChoices(context.Background(), gestor, session.ID, escolhas, agoraDeTeste)
	if err != nil {
		h.t.Fatalf("jogarAteOFim: %v", err)
	}
	return final
}

func TestBracket_ColaboradorNaoRegistra(t *testing.T) {
	h := newHarness(t)
	gestor := h.newUser("Gil", domain.RoleGestor)
	ana := h.newUser("Ana", domain.RoleColaborador)
	time := h.newTeam("Alfa", gestor)
	h.adicionar(gestor, time, ana)

	_, err := h.brackets.Create(context.Background(), ana, CreateBracketInput{
		Tema: "Filmes", Opcoes: []string{"A", "B"}, TeamIDs: []uuid.UUID{time.ID},
	})
	requireCode(t, err, domain.CodeForbidden)
}

func TestBracket_ExigeAoMenosUmTime(t *testing.T) {
	h := newHarness(t)
	gestor := h.newUser("Gil", domain.RoleGestor)

	_, err := h.brackets.Create(context.Background(), gestor, CreateBracketInput{
		Tema: "Filmes", Opcoes: []string{"A", "B"},
	})
	requireCode(t, err, domain.CodeValidation)
}

func TestBracket_GestorSoVinculaTimeQueGere(t *testing.T) {
	h := newHarness(t)
	gil := h.newUser("Gil", domain.RoleGestor)
	hugo := h.newUser("Hugo", domain.RoleGestor)
	meu := h.newTeam("Alfa", gil)
	alheio := h.newTeam("Beta", hugo)
	// Participar como colaborador não dá direito de vincular.
	h.adicionar(hugo, alheio, gil)

	_, err := h.brackets.Create(context.Background(), gil, CreateBracketInput{
		Tema: "Filmes", Opcoes: []string{"A", "B"}, TeamIDs: []uuid.UUID{meu.ID, alheio.ID},
	})
	requireCode(t, err, domain.CodeForbidden)

	// Time arquivado também não.
	h.store.teams[meu.ID].Status = domain.TeamStatusArchived
	_, err = h.brackets.Create(context.Background(), gil, CreateBracketInput{
		Tema: "Filmes", Opcoes: []string{"A", "B"}, TeamIDs: []uuid.UUID{meu.ID},
	})
	requireCode(t, err, domain.CodeForbidden)
}

func TestBracket_AdminVinculaQualquerTimeAtivo(t *testing.T) {
	h := newHarness(t)
	admin := h.newUser("Root", domain.RoleAdmin)
	gestor := h.newUser("Gil", domain.RoleGestor)
	time := h.newTeam("Alfa", gestor)

	session := h.novaChave(admin, time)
	if len(session.TeamIDs) != 1 || session.TeamIDs[0] != time.ID {
		t.Fatalf("times = %v", session.TeamIDs)
	}
}

func TestBracket_CampeaoCalculadoNoServidorERetomada(t *testing.T) {
	h := newHarness(t)
	gestor := h.newUser("Gil", domain.RoleGestor)
	time := h.newTeam("Alfa", gestor)
	session := h.novaChave(gestor, time)

	// Retomada: a chave recém-criada é a aberta.
	aberta, err := h.brackets.Open(context.Background(), gestor)
	requireNoError(t, err)
	if aberta == nil || aberta.ID != session.ID {
		t.Fatalf("aberta = %+v", aberta)
	}

	final := h.jogarAteOFim(gestor, session)
	if final.Campeao != "Matrix" || final.Vice != "Alien" || final.FinishedAt == nil {
		t.Fatalf("resultado = %q/%q, fim %v", final.Campeao, final.Vice, final.FinishedAt)
	}

	// Concluída não é mais "aberta".
	aberta, err = h.brackets.Open(context.Background(), gestor)
	requireNoError(t, err)
	if aberta != nil {
		t.Fatalf("não deveria haver chave aberta: %+v", aberta)
	}
}

func TestBracket_MudarAFinalReabreEDescartaEscolhasInvalidas(t *testing.T) {
	h := newHarness(t)
	gestor := h.newUser("Gil", domain.RoleGestor)
	time := h.newTeam("Alfa", gestor)
	session := h.jogarAteOFim(gestor, h.novaChave(gestor, time))

	// Troca a semifinal: Matrix sai, e a final que o escolhia deixa de valer.
	escolhas := map[string]string{"r0-p0": "Bacurau", "r0-p1": "Alien", "r1-p0": "Matrix"}
	reaberta, err := h.brackets.SaveChoices(context.Background(), gestor, session.ID, escolhas, agoraDeTeste)
	requireNoError(t, err)

	if reaberta.Campeao != "" || reaberta.FinishedAt != nil {
		t.Fatalf("deveria ter reaberto: %+v", reaberta)
	}
	if _, ok := reaberta.Escolhas["r1-p0"]; ok {
		t.Fatalf("escolha inválida gravada: %v", reaberta.Escolhas)
	}
}

func TestBracket_SoQuemConduzDecide(t *testing.T) {
	h := newHarness(t)
	gil := h.newUser("Gil", domain.RoleGestor)
	admin := h.newUser("Root", domain.RoleAdmin)
	time := h.newTeam("Alfa", gil)
	session := h.novaChave(gil, time)

	_, err := h.brackets.SaveChoices(context.Background(), admin, session.ID, map[string]string{}, agoraDeTeste)
	requireCode(t, err, domain.CodeForbidden)
}

func TestBracket_LeituraPorQuemGereOTime(t *testing.T) {
	h := newHarness(t)
	gil := h.newUser("Gil", domain.RoleGestor)
	apoio := h.newUser("Apoio", domain.RoleGestor)
	ana := h.newUser("Ana", domain.RoleColaborador)
	time := h.newTeam("Alfa", gil)
	if _, err := h.teams.AddMember(context.Background(), gil, time.ID, apoio.UserID, domain.TeamRoleGestorApoio); err != nil {
		t.Fatal(err)
	}
	h.adicionar(gil, time, ana)
	session := h.novaChave(gil, time)

	_, err := h.brackets.Get(context.Background(), apoio, session.ID)
	requireNoError(t, err)

	_, err = h.brackets.Get(context.Background(), ana, session.ID)
	requireCode(t, err, domain.CodeForbidden)
}

func TestBracket_PainelPorTimeEConsolidado(t *testing.T) {
	h := newHarness(t)
	gil := h.newUser("Gil", domain.RoleGestor)
	alfa := h.newTeam("Alfa", gil)
	beta := h.newTeam("Beta", gil)

	h.jogarAteOFim(gil, h.novaChave(gil, alfa, beta)) // vale para os dois
	h.novaChave(gil, beta)                            // aberta

	painelAlfa, err := h.brackets.Dashboard(context.Background(), gil, &alfa.ID, domain.Periodo90Dias, agoraDeTeste)
	requireNoError(t, err)
	if painelAlfa.Total != 1 || painelAlfa.Concluidas != 1 {
		t.Fatalf("Alfa: %d/%d", painelAlfa.Total, painelAlfa.Concluidas)
	}

	// Consolidado: a chave dos dois times conta uma vez.
	consolidado, err := h.brackets.Dashboard(context.Background(), gil, nil, "", agoraDeTeste)
	requireNoError(t, err)
	if consolidado.Total != 2 || consolidado.Concluidas != 1 {
		t.Fatalf("consolidado: %d/%d", consolidado.Total, consolidado.Concluidas)
	}
	if consolidado.Periodo != domain.Periodo90Dias {
		t.Fatalf("período padrão = %q", consolidado.Periodo)
	}
	if consolidado.UltimaConcluida == nil || consolidado.UltimaConcluida.Campeao != "Matrix" {
		t.Fatalf("última = %+v", consolidado.UltimaConcluida)
	}
}

func TestBracket_PainelAcesso(t *testing.T) {
	h := newHarness(t)
	gil := h.newUser("Gil", domain.RoleGestor)
	hugo := h.newUser("Hugo", domain.RoleGestor)
	ana := h.newUser("Ana", domain.RoleColaborador)
	alfa := h.newTeam("Alfa", gil)
	h.adicionar(gil, alfa, ana)
	h.adicionar(gil, alfa, hugo)

	_, err := h.brackets.Dashboard(context.Background(), ana, nil, "", agoraDeTeste)
	requireCode(t, err, domain.CodeForbidden)

	// Gestor global, mas só colaborador neste time.
	_, err = h.brackets.Dashboard(context.Background(), hugo, &alfa.ID, "", agoraDeTeste)
	requireCode(t, err, domain.CodeForbidden)

	_, err = h.brackets.Dashboard(context.Background(), gil, &alfa.ID, "7", agoraDeTeste)
	requireCode(t, err, domain.CodeValidation)

	inexistente := uuid.New()
	_, err = h.brackets.Dashboard(context.Background(), gil, &inexistente, "", agoraDeTeste)
	requireCode(t, err, domain.CodeNotFound)
}
