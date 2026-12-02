package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/db1group/synergy/apps/api/internal/domain"
)

// BracketUseCase cobre o registro das chaves e o painel do Brackets (PRD
// seções 3.2.2 e 3.2.5).
//
// O registro é de quem gere: a chave é vinculada a times, e só o Gestor
// daqueles times (ou o Admin) faz esse vínculo. O Colaborador continua jogando
// na tela, sem registro — decisão de 2026-12-02.
type BracketUseCase struct {
	brackets domain.BracketRepository
	teams    domain.TeamRepository
	members  domain.TeamMemberRepository
}

func NewBracketUseCase(
	brackets domain.BracketRepository,
	teams domain.TeamRepository,
	members domain.TeamMemberRepository,
) *BracketUseCase {
	return &BracketUseCase{brackets: brackets, teams: teams, members: members}
}

// CreateBracketInput descreve uma chave nova. Opcoes chega na ordem da primeira
// rodada, já embaralhada pelo cliente — o sorteio de quem recebe bye é dele.
type CreateBracketInput struct {
	Tema    string
	Opcoes  []string
	TeamIDs []uuid.UUID
}

func exigirQuemGere(actor domain.Actor, mensagem string) error {
	if actor.IsAdmin() || actor.Role == domain.RoleGestor {
		return nil
	}
	return domain.Forbidden("%s", mensagem)
}

// Create registra uma chave para um ou mais times que o ator gere.
func (uc *BracketUseCase) Create(
	ctx context.Context,
	actor domain.Actor,
	input CreateBracketInput,
) (*domain.BracketSession, error) {
	if err := exigirQuemGere(actor, "o registro de chaves é de quem gere times"); err != nil {
		return nil, err
	}

	tema, opcoes, err := domain.ValidarChave(input.Tema, input.Opcoes)
	if err != nil {
		return nil, err
	}

	if len(input.TeamIDs) == 0 {
		return nil, domain.Validation("escolha ao menos um time para a chave")
	}

	geridos, err := timesAtivosGeridos(ctx, uc.teams, uc.members, actor)
	if err != nil {
		return nil, err
	}
	permitidos := make(map[uuid.UUID]bool, len(geridos))
	for _, time := range geridos {
		permitidos[time.ID] = true
	}

	vistos := map[uuid.UUID]bool{}
	teamIDs := make([]uuid.UUID, 0, len(input.TeamIDs))
	for _, id := range input.TeamIDs {
		if vistos[id] {
			continue
		}
		vistos[id] = true
		// Inexistente, arquivado ou alheio dão o mesmo erro: quem não gere o
		// time não precisa saber qual dos três é o caso.
		if !permitidos[id] {
			return nil, domain.Forbidden("você só pode registrar chaves para times ativos que gere")
		}
		teamIDs = append(teamIDs, id)
	}

	session := &domain.BracketSession{
		ID:        uuid.New(),
		CreatedBy: actor.UserID,
		Tema:      tema,
		Opcoes:    opcoes,
		Escolhas:  map[string]string{},
		TeamIDs:   teamIDs,
	}
	if err := uc.brackets.Create(ctx, session); err != nil {
		return nil, err
	}
	return session, nil
}

// Open devolve a chave aberta mais recente do ator, para retomar depois de
// recarregar a página. Sem chave aberta, devolve (nil, nil).
func (uc *BracketUseCase) Open(ctx context.Context, actor domain.Actor) (*domain.BracketSession, error) {
	session, err := uc.brackets.FindOpenByCreator(ctx, actor.UserID)
	if err != nil {
		if domain.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return session, nil
}

// SaveChoices substitui as escolhas da chave e recalcula campeão e vice no
// servidor. Só quem conduz a chave pode decidir os confrontos.
//
// Escolhas que não valem mais (de um lado que saiu da partida) são descartadas
// antes de gravar, então o banco guarda só o que a chave de fato mostra.
// Mudar a final de uma chave concluída reabre ou refecha conforme o resultado.
func (uc *BracketUseCase) SaveChoices(
	ctx context.Context,
	actor domain.Actor,
	sessionID uuid.UUID,
	escolhas map[string]string,
	agora time.Time,
) (*domain.BracketSession, error) {
	session, err := uc.brackets.FindByID(ctx, sessionID)
	if err != nil {
		if domain.IsNotFound(err) {
			return nil, domain.NotFound("chave não encontrada")
		}
		return nil, err
	}
	if session.CreatedBy != actor.UserID {
		return nil, domain.Forbidden("só quem conduz a chave decide os confrontos")
	}

	campeao, vice, efetivas := domain.ResultadoDaChave(session.Opcoes, escolhas)

	switch {
	case campeao == "":
		session.FinishedAt = nil
	case session.FinishedAt == nil || campeao != session.Campeao:
		// Concluída agora, ou com outro campeão: a conclusão é este momento.
		momento := agora
		session.FinishedAt = &momento
	}
	session.Escolhas = efetivas
	session.Campeao = campeao
	session.Vice = vice
	session.UpdatedAt = agora

	if err := uc.brackets.UpdateResult(ctx, session); err != nil {
		return nil, err
	}
	return session, nil
}

// Get devolve uma chave para leitura: quem a conduziu, o Admin, ou quem gere
// algum dos times dela.
func (uc *BracketUseCase) Get(ctx context.Context, actor domain.Actor, sessionID uuid.UUID) (*domain.BracketSession, error) {
	session, err := uc.brackets.FindByID(ctx, sessionID)
	if err != nil {
		if domain.IsNotFound(err) {
			return nil, domain.NotFound("chave não encontrada")
		}
		return nil, err
	}

	if actor.IsAdmin() || session.CreatedBy == actor.UserID {
		return session, nil
	}
	for _, teamID := range session.TeamIDs {
		membro, err := uc.members.FindByTeamAndUser(ctx, teamID, actor.UserID)
		if err != nil {
			if domain.IsNotFound(err) {
				continue
			}
			return nil, err
		}
		if membro.Role.IsManager() {
			return session, nil
		}
	}
	return nil, domain.Forbidden("a chave pertence a times que você não gere")
}

// PainelDoBrackets é o painel de um recorte de times.
type PainelDoBrackets struct {
	Times   []domain.Team
	Periodo domain.PeriodoDoPainel
	domain.PainelBrackets
}

// Dashboard monta o painel de UM time (teamID) ou de todos os que o ator gere
// (teamID nil). Mesma regra de acesso do Radar.
func (uc *BracketUseCase) Dashboard(
	ctx context.Context,
	actor domain.Actor,
	teamID *uuid.UUID,
	periodo domain.PeriodoDoPainel,
	agora time.Time,
) (*PainelDoBrackets, error) {
	if err := exigirQuemGere(actor, "o painel do Brackets é de quem gere times"); err != nil {
		return nil, err
	}
	if periodo == "" {
		periodo = domain.Periodo90Dias
	}
	if !periodo.Valid() {
		return nil, domain.Validation("período inválido: use 30, 90 ou all")
	}

	times, err := uc.recorte(ctx, actor, teamID)
	if err != nil {
		return nil, err
	}

	ids := make([]uuid.UUID, 0, len(times))
	for _, time := range times {
		ids = append(ids, time.ID)
	}

	inicio := periodo.Inicio(agora)
	chaves, err := uc.brackets.ListByTeams(ctx, ids, inicio)
	if err != nil {
		return nil, err
	}

	return &PainelDoBrackets{
		Times:          times,
		Periodo:        periodo,
		PainelBrackets: domain.MontarPainel(chaves, inicio, agora),
	}, nil
}

// recorte resolve quais times entram no painel.
func (uc *BracketUseCase) recorte(ctx context.Context, actor domain.Actor, teamID *uuid.UUID) ([]domain.Team, error) {
	if teamID == nil {
		return timesAtivosGeridos(ctx, uc.teams, uc.members, actor)
	}

	team, err := uc.teams.FindByID(ctx, *teamID)
	if err != nil {
		if domain.IsNotFound(err) {
			return nil, domain.NotFound("time não encontrado")
		}
		return nil, err
	}
	if !actor.IsAdmin() {
		membro, err := uc.members.FindByTeamAndUser(ctx, team.ID, actor.UserID)
		if err != nil {
			if domain.IsNotFound(err) {
				return nil, domain.Forbidden("você não é membro deste time")
			}
			return nil, err
		}
		if !membro.Role.IsManager() {
			return nil, domain.Forbidden("o painel do Brackets é de quem gere o time")
		}
	}
	if team.IsArchived() {
		return nil, domain.Conflict("o time está arquivado")
	}
	return []domain.Team{*team}, nil
}
