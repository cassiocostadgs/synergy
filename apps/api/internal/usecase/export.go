package usecase

import (
	"context"
	"sort"
	"time"

	"github.com/google/uuid"

	"github.com/db1group/synergy/apps/api/internal/domain"
)

// ExportUseCase monta a exportação dos times para ferramentas externas, como
// uma IA (PRD seção 3.5).
//
// O que sai daqui é o que o gestor já enxerga nas telas — times que ele gere,
// membros, Personal Map e motivadores — num formato só. Nada além: credenciais
// (senha, vínculo com a Microsoft) e dados sem regra (XP e nível) ficam de fora.
type ExportUseCase struct {
	teams      domain.TeamRepository
	members    domain.TeamMemberRepository
	users      domain.UserRepository
	profiles   domain.ProfileRepository
	motivators domain.MotivatorRepository
}

func NewExportUseCase(
	teams domain.TeamRepository,
	members domain.TeamMemberRepository,
	users domain.UserRepository,
	profiles domain.ProfileRepository,
	motivators domain.MotivatorRepository,
) *ExportUseCase {
	return &ExportUseCase{teams: teams, members: members, users: users, profiles: profiles, motivators: motivators}
}

// TopMotivadores é quantos motivadores saem na exportação: os principais, que
// são o que orienta uma conversa. O ranking completo continua no Radar.
const TopMotivadores = 3

// TimeExportado é um time na lista da exportação.
type TimeExportado struct {
	Time     domain.Team
	MeuPapel domain.TeamRole
	Membros  int
}

// MotivadorExportado é um dos motivadores principais de alguém.
type MotivadorExportado struct {
	Posicao   int
	Motivador domain.Motivator
	domain.MotivatorInfo
}

// MotivadoresExportados resume o Moving Motivators de uma pessoa.
type MotivadoresExportados struct {
	Respondeu         bool
	RespondidoEm      *time.Time
	DiasDesdeResposta int
	PrecisaRevisar    bool
	Principais        []MotivadorExportado
}

// PessoaExportada é uma pessoa do time com tudo o que o gestor pode ver dela.
type PessoaExportada struct {
	User        domain.User
	PapelNoTime domain.TeamRole
	domain.PersonalInfo
	Motivadores MotivadoresExportados
}

// exigirGestao: a exportação é de quem gere, como o Radar.
func exigirGestao(actor domain.Actor) error {
	if actor.IsAdmin() || actor.Role == domain.RoleGestor {
		return nil
	}
	return domain.Forbidden("a exportação é exclusiva de Gestor e Admin")
}

// Teams lista os times ativos que o ator gere (todos os ativos, para o Admin).
func (uc *ExportUseCase) Teams(ctx context.Context, actor domain.Actor) ([]TimeExportado, error) {
	if err := exigirGestao(actor); err != nil {
		return nil, err
	}
	times, err := timesAtivosGeridos(ctx, uc.teams, uc.members, actor)
	if err != nil {
		return nil, err
	}
	papeis, err := uc.members.ListRolesByUser(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}

	saida := make([]TimeExportado, 0, len(times))
	for _, team := range times {
		membros, err := uc.members.ListByTeam(ctx, team.ID)
		if err != nil {
			return nil, err
		}
		saida = append(saida, TimeExportado{Time: team, MeuPapel: papeis[team.ID], Membros: len(membros)})
	}
	return saida, nil
}

// People devolve as pessoas de UM time que o ator gere, com os dados de
// cada uma. Inclui gestores e inativos — a situação de cada um vai junto, para
// a ferramenta decidir o que fazer com ela.
func (uc *ExportUseCase) People(
	ctx context.Context,
	actor domain.Actor,
	teamID uuid.UUID,
	agora time.Time,
) (*domain.Team, []PessoaExportada, error) {
	team, err := uc.timeGeridoAtivo(ctx, actor, teamID)
	if err != nil {
		return nil, nil, err
	}

	membros, err := uc.members.ListByTeam(ctx, team.ID)
	if err != nil {
		return nil, nil, err
	}
	ids := make([]uuid.UUID, 0, len(membros))
	for _, membro := range membros {
		ids = append(ids, membro.UserID)
	}
	rankings, err := uc.motivators.FindByUsers(ctx, ids)
	if err != nil {
		return nil, nil, err
	}

	pessoas := make([]PessoaExportada, 0, len(membros))
	for _, membro := range membros {
		pessoa, err := uc.pessoaExportada(ctx, membro.UserID, membro.Role)
		if err != nil {
			return nil, nil, err
		}
		pessoa.Motivadores = motivadoresExportados(rankings[membro.UserID], agora)
		pessoas = append(pessoas, *pessoa)
	}

	sort.SliceStable(pessoas, func(i, j int) bool { return pessoas[i].User.Name < pessoas[j].User.Name })
	return team, pessoas, nil
}

// timeGeridoAtivo carrega o time e confirma que o ator o gere (Admin gere
// todos) e que ele não está arquivado — nessa ordem, para quem não gere não
// descobrir que o time foi arquivado.
func (uc *ExportUseCase) timeGeridoAtivo(ctx context.Context, actor domain.Actor, teamID uuid.UUID) (*domain.Team, error) {
	if err := exigirGestao(actor); err != nil {
		return nil, err
	}

	team, err := uc.teams.FindByID(ctx, teamID)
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
			return nil, domain.Forbidden("a exportação do time é de quem o gere")
		}
	}

	if team.IsArchived() {
		return nil, domain.Conflict("o time está arquivado")
	}
	return team, nil
}

// pessoaExportada junta cadastro e Personal Map de uma pessoa.
func (uc *ExportUseCase) pessoaExportada(
	ctx context.Context,
	userID uuid.UUID,
	papel domain.TeamRole,
) (*PessoaExportada, error) {
	user, err := uc.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Credenciais saem zeradas já aqui, e não só no DTO: um campo novo na
	// resposta nunca consegue vazá-las por engano.
	semCredenciais := *user
	semCredenciais.PasswordHash = ""
	semCredenciais.MicrosoftOID = ""
	pessoa := &PessoaExportada{User: semCredenciais, PapelNoTime: papel}

	// Perfil ausente não impede a exportação: a pessoa sai sem os campos.
	perfil, err := uc.profiles.FindByUserID(ctx, userID)
	switch {
	case err == nil:
		pessoa.PersonalInfo = domain.PersonalInfo{
			Hobby: perfil.Hobby, FavoriteSong: perfil.FavoriteSong, FavoriteArtist: perfil.FavoriteArtist,
		}
	case !domain.IsNotFound(err):
		return nil, err
	}
	return pessoa, nil
}

func motivadoresExportados(ranking *domain.MotivatorRanking, agora time.Time) MotivadoresExportados {
	saida := MotivadoresExportados{Principais: []MotivadorExportado{}}
	if ranking == nil || !ranking.Preenchido() {
		return saida
	}

	respondidoEm := ranking.UpdatedAt
	dias, _ := ranking.DiasDesdeResposta(agora)
	saida.Respondeu = true
	saida.RespondidoEm = &respondidoEm
	saida.DiasDesdeResposta = dias
	saida.PrecisaRevisar = ranking.PrecisaRevisar(agora)

	for indice, motivador := range ranking.Ordem {
		if indice == TopMotivadores {
			break
		}
		saida.Principais = append(saida.Principais, MotivadorExportado{
			Posicao:       indice + 1,
			Motivador:     motivador,
			MotivatorInfo: domain.InfoDosMotivadores[motivador],
		})
	}
	return saida
}
