package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/db1group/synergy/apps/api/internal/domain"
)

// PersonalMapUseCase cobre o Personal Map — "Conheça o Time" (PRD seção 3.2.6).
//
// A regra de acesso é o oposto da do Radar: lá só quem gere vê, porque
// motivação é dado sensível; aqui **qualquer membro** vê os colegas do time,
// porque o objetivo é aproximar as pessoas. Por isso a leitura entrega apenas
// nome, hobby, música e banda — nada que a pessoa não tenha escolhido
// compartilhar.
type PersonalMapUseCase struct {
	teams    domain.TeamRepository
	members  domain.TeamMemberRepository
	profiles domain.ProfileRepository
}

func NewPersonalMapUseCase(
	teams domain.TeamRepository,
	members domain.TeamMemberRepository,
	profiles domain.ProfileRepository,
) *PersonalMapUseCase {
	return &PersonalMapUseCase{teams: teams, members: members, profiles: profiles}
}

// PessoaDoMapa é o card de uma pessoa no Personal Map.
type PessoaDoMapa struct {
	UserID uuid.UUID
	Nome   string
	domain.PersonalInfo
	// Times em que a pessoa aparece, entre os que estão sendo vistos. Na visão
	// de um time só, é sempre esse time.
	Times []domain.Team
}

// MapaDoTime é o Personal Map de um conjunto de times (um só, ou todos os do
// ator, na visão consolidada).
type MapaDoTime struct {
	Times   []domain.Team
	Pessoas []PessoaDoMapa
}

// ForTeam devolve o Personal Map de UM time. Admin vê qualquer time; os demais,
// só os times de que participam, com qualquer papel.
func (uc *PersonalMapUseCase) ForTeam(ctx context.Context, actor domain.Actor, teamID uuid.UUID) (*MapaDoTime, error) {
	team, err := uc.teams.FindByID(ctx, teamID)
	if err != nil {
		if domain.IsNotFound(err) {
			return nil, domain.NotFound("time não encontrado")
		}
		return nil, err
	}

	if !actor.IsAdmin() {
		if _, err := uc.members.FindByTeamAndUser(ctx, team.ID, actor.UserID); err != nil {
			if domain.IsNotFound(err) {
				return nil, domain.Forbidden("você não é membro deste time")
			}
			return nil, err
		}
	}

	// Checado depois do vínculo, para quem não é do time não descobrir nada
	// sobre ele — nem que foi arquivado.
	if team.IsArchived() {
		return nil, domain.Conflict("o time está arquivado")
	}

	return uc.montar(ctx, []domain.Team{*team})
}

// ForAllMyTeams consolida os times ativos do ator (todos os ativos, para o
// Admin). Cada pessoa aparece uma vez, com a lista dos times em que está.
func (uc *PersonalMapUseCase) ForAllMyTeams(ctx context.Context, actor domain.Actor) (*MapaDoTime, error) {
	var (
		times []domain.Team
		err   error
	)
	if actor.IsAdmin() {
		times, err = uc.teams.List(ctx)
	} else {
		times, err = uc.teams.ListByUser(ctx, actor.UserID)
	}
	if err != nil {
		return nil, err
	}

	return uc.montar(ctx, apenasAtivos(times))
}

// montar lê as pessoas dos times numa consulta só e junta os vínculos de cada
// uma num único card, preservando a ordem por nome que vem do repositório.
func (uc *PersonalMapUseCase) montar(ctx context.Context, times []domain.Team) (*MapaDoTime, error) {
	mapa := &MapaDoTime{Times: times, Pessoas: []PessoaDoMapa{}}
	if len(times) == 0 {
		return mapa, nil
	}

	ids := make([]uuid.UUID, 0, len(times))
	porID := make(map[uuid.UUID]domain.Team, len(times))
	for _, time := range times {
		ids = append(ids, time.ID)
		porID[time.ID] = time
	}

	entradas, err := uc.profiles.ListPersonalMap(ctx, ids)
	if err != nil {
		return nil, err
	}

	posicao := map[uuid.UUID]int{}
	for _, entrada := range entradas {
		time, ok := porID[entrada.TeamID]
		if !ok {
			continue
		}
		if indice, visto := posicao[entrada.UserID]; visto {
			mapa.Pessoas[indice].Times = append(mapa.Pessoas[indice].Times, time)
			continue
		}
		posicao[entrada.UserID] = len(mapa.Pessoas)
		mapa.Pessoas = append(mapa.Pessoas, PessoaDoMapa{
			UserID:       entrada.UserID,
			Nome:         entrada.UserName,
			PersonalInfo: entrada.PersonalInfo,
			Times:        []domain.Team{time},
		})
	}

	return mapa, nil
}
