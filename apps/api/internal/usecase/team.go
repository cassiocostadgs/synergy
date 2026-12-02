package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/db1group/synergy/apps/api/internal/domain"
)

// TeamUseCase concentra as regras de negócio do Épico 3.1 (Gestão de Times e Membros).
//
// Regra de Negócio 1: todo time possui exatamente 1 Gestor Principal e no máximo
// 1 Gestor de Apoio.
// Regra de Negócio 2: o acesso de novos colaboradores ao time é controlado
// exclusivamente pelos Gestores do próprio time (Admin global também pode agir).
type TeamUseCase struct {
	teams      domain.TeamRepository
	members    domain.TeamMemberRepository
	users      domain.UserRepository
	motivators domain.MotivatorRepository
}

func NewTeamUseCase(
	teams domain.TeamRepository,
	members domain.TeamMemberRepository,
	users domain.UserRepository,
	motivators domain.MotivatorRepository,
) *TeamUseCase {
	return &TeamUseCase{teams: teams, members: members, users: users, motivators: motivators}
}

// CreateTeamInput descreve a criação de um time. PrincipalUserID é opcional para
// um Gestor (assume a si mesmo) e obrigatório para um Admin.
type CreateTeamInput struct {
	Name            string
	PrincipalUserID uuid.UUID
}

// Create cadastra um time já com o seu Gestor Principal (RN1).
func (uc *TeamUseCase) Create(ctx context.Context, actor domain.Actor, input CreateTeamInput) (*domain.Team, error) {
	if !actor.IsAdmin() && actor.Role != domain.RoleGestor {
		return nil, domain.Forbidden("apenas Admin ou Gestor podem criar times")
	}

	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, domain.Validation("o nome do time é obrigatório")
	}

	principalID := input.PrincipalUserID
	if principalID == uuid.Nil {
		if actor.IsAdmin() {
			return nil, domain.Validation("informe o Gestor Principal do time")
		}
		principalID = actor.UserID
	}

	// Um Gestor só pode criar times liderados por ele mesmo; designar outra pessoa
	// como Gestor Principal é prerrogativa do Admin.
	if !actor.IsAdmin() && principalID != actor.UserID {
		return nil, domain.Forbidden("um Gestor só pode criar times sob sua própria liderança")
	}

	if err := uc.assertCanBePrincipal(ctx, principalID); err != nil {
		return nil, err
	}

	team := &domain.Team{
		ID:     uuid.New(),
		Name:   name,
		Status: domain.TeamStatusActive,
	}
	principal := &domain.TeamMember{
		ID:     uuid.New(),
		TeamID: team.ID,
		UserID: principalID,
		Role:   domain.TeamRoleGestorPrincipal,
	}

	if err := uc.teams.Create(ctx, team, principal); err != nil {
		return nil, err
	}
	return team, nil
}

// Get retorna um time visível para o ator (Admin vê todos; membros veem o próprio).
func (uc *TeamUseCase) Get(ctx context.Context, actor domain.Actor, teamID uuid.UUID) (*domain.Team, error) {
	team, err := uc.loadTeam(ctx, teamID)
	if err != nil {
		return nil, err
	}
	if err := uc.requireTeamAccess(ctx, actor, team.ID); err != nil {
		return nil, err
	}
	return team, nil
}

// TimeComPapel é um time acompanhado do papel que o ator exerce nele.
// MeuPapel fica vazio quando o ator não é membro — caso possível para o Admin,
// que vê todos os times.
type TimeComPapel struct {
	Time     domain.Team
	MeuPapel domain.TeamRole
}

// List retorna todos os times para o Admin e apenas os times do próprio usuário
// para os demais papéis, cada um com o papel que o ator exerce nele.
//
// O papel vai junto para a interface não precisar consultar os membros de cada
// time só para saber o que o usuário pode fazer ali.
func (uc *TeamUseCase) List(ctx context.Context, actor domain.Actor) ([]TimeComPapel, error) {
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

	papeis, err := uc.members.ListRolesByUser(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}

	resultado := make([]TimeComPapel, 0, len(times))
	for _, time := range times {
		resultado = append(resultado, TimeComPapel{Time: time, MeuPapel: papeis[time.ID]})
	}
	return resultado, nil
}

// Update altera os dados cadastrais do time.
func (uc *TeamUseCase) Update(ctx context.Context, actor domain.Actor, teamID uuid.UUID, name string) (*domain.Team, error) {
	team, err := uc.loadActiveTeam(ctx, teamID)
	if err != nil {
		return nil, err
	}
	if err := uc.requireTeamManager(ctx, actor, team.ID); err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, domain.Validation("o nome do time é obrigatório")
	}

	team.Name = trimmed
	if err := uc.teams.Update(ctx, team); err != nil {
		return nil, err
	}
	return team, nil
}

// Archive arquiva o time, bloqueando alterações posteriores de membros.
func (uc *TeamUseCase) Archive(ctx context.Context, actor domain.Actor, teamID uuid.UUID) (*domain.Team, error) {
	team, err := uc.loadTeam(ctx, teamID)
	if err != nil {
		return nil, err
	}
	if err := uc.requireTeamManager(ctx, actor, team.ID); err != nil {
		return nil, err
	}
	if team.IsArchived() {
		return nil, domain.Conflict("o time já está arquivado")
	}

	team.Status = domain.TeamStatusArchived
	if err := uc.teams.Update(ctx, team); err != nil {
		return nil, err
	}
	return team, nil
}

// ListMembers devolve o painel de membros do time.
func (uc *TeamUseCase) ListMembers(ctx context.Context, actor domain.Actor, teamID uuid.UUID) ([]domain.TeamMemberView, error) {
	team, err := uc.loadTeam(ctx, teamID)
	if err != nil {
		return nil, err
	}
	if err := uc.requireTeamAccess(ctx, actor, team.ID); err != nil {
		return nil, err
	}
	return uc.members.ListByTeam(ctx, team.ID)
}

// AddMember adiciona um usuário ao time (RN2) respeitando os limites de gestores (RN1).
func (uc *TeamUseCase) AddMember(
	ctx context.Context,
	actor domain.Actor,
	teamID, userID uuid.UUID,
	role domain.TeamRole,
) (*domain.TeamMember, error) {
	team, err := uc.loadActiveTeam(ctx, teamID)
	if err != nil {
		return nil, err
	}
	if err := uc.requireTeamManager(ctx, actor, team.ID); err != nil {
		return nil, err
	}
	if !role.Valid() {
		return nil, domain.Validation("papel de time inválido: %q", role)
	}
	// RN1: o Gestor Principal é definido na criação do time e só muda por transferência.
	if role == domain.TeamRoleGestorPrincipal {
		return nil, domain.Conflict("o time já possui um Gestor Principal; use a transferência de liderança")
	}
	if role == domain.TeamRoleGestorApoio {
		if err := uc.assertNoSupportManager(ctx, team.ID); err != nil {
			return nil, err
		}
		if err := uc.assertCanBePrincipal(ctx, userID); err != nil {
			return nil, err
		}
	}

	usuario, err := uc.loadUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !usuario.IsActive() {
		return nil, domain.Conflict("%s está com o acesso inativo e não pode ser adicionado", usuario.Name)
	}

	existing, err := uc.findMember(ctx, team.ID, userID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, domain.Conflict("o usuário já é membro deste time")
	}

	member := &domain.TeamMember{
		ID:     uuid.New(),
		TeamID: team.ID,
		UserID: userID,
		Role:   role,
	}
	if err := uc.members.Add(ctx, member); err != nil {
		return nil, err
	}
	return member, nil
}

// ChangeMemberRole altera o papel de um membro dentro do time (RN1 + RN2).
func (uc *TeamUseCase) ChangeMemberRole(
	ctx context.Context,
	actor domain.Actor,
	teamID, userID uuid.UUID,
	newRole domain.TeamRole,
) (*domain.TeamMember, error) {
	team, err := uc.loadActiveTeam(ctx, teamID)
	if err != nil {
		return nil, err
	}
	if err := uc.requireTeamManager(ctx, actor, team.ID); err != nil {
		return nil, err
	}
	if !newRole.Valid() {
		return nil, domain.Validation("papel de time inválido: %q", newRole)
	}

	member, err := uc.findMember(ctx, team.ID, userID)
	if err != nil {
		return nil, err
	}
	if member == nil {
		return nil, domain.NotFound("o usuário não é membro deste time")
	}
	if member.Role == newRole {
		return member, nil
	}

	// RN1: promover a Gestor Principal é transferência de liderança, não troca de papel.
	if newRole == domain.TeamRoleGestorPrincipal {
		return nil, domain.Conflict("para definir um novo Gestor Principal use a transferência de liderança")
	}
	// RN1: o time não pode ficar sem Gestor Principal.
	if member.Role == domain.TeamRoleGestorPrincipal {
		return nil, domain.Conflict("não é possível alterar o papel do Gestor Principal: transfira a liderança antes")
	}
	if newRole == domain.TeamRoleGestorApoio {
		if err := uc.assertNoSupportManager(ctx, team.ID); err != nil {
			return nil, err
		}
		if err := uc.assertCanBePrincipal(ctx, userID); err != nil {
			return nil, err
		}
	}

	if err := uc.members.UpdateRole(ctx, team.ID, userID, newRole); err != nil {
		return nil, err
	}
	member.Role = newRole
	return member, nil
}

// RemoveMember desvincula um membro do time (RN2), preservando o Gestor Principal (RN1).
func (uc *TeamUseCase) RemoveMember(ctx context.Context, actor domain.Actor, teamID, userID uuid.UUID) error {
	team, err := uc.loadActiveTeam(ctx, teamID)
	if err != nil {
		return err
	}
	if err := uc.requireTeamManager(ctx, actor, team.ID); err != nil {
		return err
	}

	member, err := uc.findMember(ctx, team.ID, userID)
	if err != nil {
		return err
	}
	if member == nil {
		return domain.NotFound("o usuário não é membro deste time")
	}
	if member.Role == domain.TeamRoleGestorPrincipal {
		return domain.Conflict("não é possível remover o Gestor Principal: transfira a liderança antes")
	}

	return uc.members.Remove(ctx, team.ID, userID)
}

// TransferPrincipal move a liderança do time para outro membro, mantendo sempre
// exatamente um Gestor Principal (RN1). O gestor anterior passa a Colaborador.
func (uc *TeamUseCase) TransferPrincipal(ctx context.Context, actor domain.Actor, teamID, newPrincipalUserID uuid.UUID) error {
	team, err := uc.loadActiveTeam(ctx, teamID)
	if err != nil {
		return err
	}

	current, err := uc.members.FindByTeamAndRole(ctx, team.ID, domain.TeamRoleGestorPrincipal)
	if err != nil {
		if domain.IsNotFound(err) {
			return domain.Conflict("o time está sem Gestor Principal; contate um Admin")
		}
		return err
	}

	// Só o próprio Gestor Principal ou um Admin podem transferir a liderança.
	if !actor.IsAdmin() && actor.UserID != current.UserID {
		return domain.Forbidden("apenas o Gestor Principal atual ou um Admin podem transferir a liderança")
	}
	if current.UserID == newPrincipalUserID {
		return domain.Conflict("o usuário já é o Gestor Principal deste time")
	}

	target, err := uc.findMember(ctx, team.ID, newPrincipalUserID)
	if err != nil {
		return err
	}
	if target == nil {
		return domain.NotFound("o novo Gestor Principal precisa ser membro do time")
	}
	if err := uc.assertCanBePrincipal(ctx, newPrincipalUserID); err != nil {
		return err
	}

	return uc.members.TransferPrincipal(ctx, team.ID, current.UserID, newPrincipalUserID)
}

// MembroPendente descreve alguém do time cuja dinâmica precisa de atenção.
type MembroPendente struct {
	UserID            uuid.UUID
	Nome              string
	Respondeu         bool
	DiasDesdeResposta int
}

// MembroDoRadar é a linha de uma pessoa no mapa de calor individual.
type MembroDoRadar struct {
	UserID uuid.UUID
	Nome   string
	// NomeDoTime só vem preenchido na visão consolidada, em que a mesma tabela
	// mistura gente de times diferentes e a coluna passa a fazer falta.
	NomeDoTime  string
	PapelNoTime domain.TeamRole
	Respondeu   bool
	// Posicoes traz a colocação (1 a 10) que a pessoa deu a cada motivador.
	// Vazio para quem não respondeu.
	Posicoes          map[domain.Motivator]int
	DiasDesdeResposta int
	PrecisaRevisar    bool
}

// MotivatorsDoTime é a visão dos motivadores de um time (o "Radar").
//
// Todas as contagens e o placar consideram **apenas os colaboradores** do time:
// quem exerce papel de gestão fica fora, inclusive dos números.
type MotivatorsDoTime struct {
	Time *domain.Team
	// TotalMembros conta só colaboradores. Zero significa um time formado
	// apenas por gestores — situação normal em time recém-criado.
	TotalMembros int
	Responderam  int
	Placar       []domain.MotivatorTeamScore
	// Membros traz a resposta individual de cada pessoa do time, para o mapa de
	// calor. Contém dado pessoal de motivação — ver a nota de acesso abaixo.
	Membros []MembroDoRadar
	// Pendentes reúne quem não respondeu e quem está com a revisão vencida.
	Pendentes []MembroPendente
}

// MotivatorsOverview monta o Radar de UM time.
//
// Devolve o placar agregado E as respostas individuais de cada membro, que
// alimentam o mapa de calor da tela.
//
// A exposição do individual foi uma decisão explícita de produto (PRD seção
// 3.2.4): motivação individual é dado sensível, e por isso o acesso é restrito
// aos Gestores do próprio time e ao Admin — a mesma regra que governa a
// administração do time (RN2). Colaborador não acessa.
func (uc *TeamUseCase) MotivatorsOverview(
	ctx context.Context,
	actor domain.Actor,
	teamID uuid.UUID,
	agora time.Time,
) (*MotivatorsDoTime, error) {
	team, err := uc.loadTeam(ctx, teamID)
	if err != nil {
		return nil, err
	}
	if err := uc.requireTeamManager(ctx, actor, team.ID); err != nil {
		return nil, err
	}

	todos, err := uc.members.ListByTeam(ctx, team.ID)
	if err != nil {
		return nil, err
	}

	// O Radar retrata os colaboradores, não quem os gere: a visão existe para o
	// gestor olhar a equipe. Incluir a resposta dele misturaria quem observa com
	// quem é observado, e num time pequeno a própria resposta chegaria a
	// dominar a média.
	membros := make([]domain.TeamMemberView, 0, len(todos))
	for _, membro := range todos {
		if membro.Role.IsManager() {
			continue
		}
		membros = append(membros, membro)
	}

	radar, err := uc.radarDeMembros(ctx, membros, nil, agora)
	if err != nil {
		return nil, err
	}

	return &MotivatorsDoTime{
		Time:         team,
		TotalMembros: len(membros),
		Responderam:  len(radar.respondidos),
		Placar:       domain.AgregarMotivators(radar.respondidos),
		Membros:      radar.linhas,
		Pendentes:    radar.pendentes,
	}, nil
}

// MotivatorsConsolidado é o Radar de VÁRIOS times somados (PRD seção 3.2.4).
type MotivatorsConsolidado struct {
	// Times que entraram na conta, na ordem em que foram somados.
	Times        []domain.Team
	TotalMembros int
	Responderam  int
	Placar       []domain.MotivatorTeamScore
	Membros      []MembroDoRadar
	Pendentes    []MembroPendente
}

// MotivatorsOverviewGeral consolida o Radar de todos os times que o ator gere
// (todos os ativos, no caso do Admin).
//
// Duas regras dão sentido ao número consolidado:
//
//   - **Cada pessoa conta uma vez.** Quem participa de dois times entraria duas
//     vezes na média e pesaria o dobro de um colega — o placar deixaria de
//     descrever o conjunto de pessoas para descrever o conjunto de vínculos.
//   - **Quem gere QUALQUER um dos times fica de fora**, mesmo sendo colaborador
//     em outro. É a mesma separação entre quem observa e quem é observado da
//     visão por time; aqui ela precisa valer no conjunto, senão o gestor de um
//     time reapareceria pela porta do outro.
func (uc *TeamUseCase) MotivatorsOverviewGeral(
	ctx context.Context,
	actor domain.Actor,
	agora time.Time,
) (*MotivatorsConsolidado, error) {
	times, err := uc.timesQueGere(ctx, actor)
	if err != nil {
		return nil, err
	}

	// Uma consulta de membros por time. São poucos times por gestor, e um IN
	// único economizaria uma ida ao banco ao custo de um método de repositório
	// que só esta tela usaria.
	porTime := make([][]domain.TeamMemberView, 0, len(times))
	gestores := map[uuid.UUID]bool{}
	for _, time := range times {
		membros, err := uc.members.ListByTeam(ctx, time.ID)
		if err != nil {
			return nil, err
		}
		porTime = append(porTime, membros)
		for _, membro := range membros {
			if membro.Role.IsManager() {
				gestores[membro.UserID] = true
			}
		}
	}

	nomeDoTime := make(map[uuid.UUID]string, len(times))
	for _, time := range times {
		nomeDoTime[time.ID] = time.Name
	}

	vistos := map[uuid.UUID]bool{}
	membros := []domain.TeamMemberView{}
	for _, doTime := range porTime {
		for _, membro := range doTime {
			if membro.Role.IsManager() || gestores[membro.UserID] || vistos[membro.UserID] {
				continue
			}
			vistos[membro.UserID] = true
			membros = append(membros, membro)
		}
	}

	radar, err := uc.radarDeMembros(ctx, membros, nomeDoTime, agora)
	if err != nil {
		return nil, err
	}

	return &MotivatorsConsolidado{
		Times:        times,
		TotalMembros: len(membros),
		Responderam:  len(radar.respondidos),
		Placar:       domain.AgregarMotivators(radar.respondidos),
		Membros:      radar.linhas,
		Pendentes:    radar.pendentes,
	}, nil
}

// timesQueGere devolve os times ativos sob responsabilidade do ator.
//
// Admin enxerga todos os ativos, como já acontece na listagem de times.
func (uc *TeamUseCase) timesQueGere(
	ctx context.Context,
	actor domain.Actor,
) ([]domain.Team, error) {
	if !actor.IsAdmin() && actor.Role != domain.RoleGestor {
		return nil, domain.Forbidden("você não tem acesso ao Radar")
	}
	return timesAtivosGeridos(ctx, uc.teams, uc.members, actor)
}

// timesAtivosGeridos é a regra de "quais times esta pessoa gere", comum ao
// Radar e ao painel do Brackets: o Admin, todos os ativos; os demais, os ativos
// em que exercem papel de gestão (Principal ou Apoio). Participar como
// colaborador não basta (RN2). Não checa o papel global — isso fica com quem
// chama, que sabe qual mensagem dar.
func timesAtivosGeridos(
	ctx context.Context,
	teams domain.TeamRepository,
	members domain.TeamMemberRepository,
	actor domain.Actor,
) ([]domain.Team, error) {
	if actor.IsAdmin() {
		todos, err := teams.List(ctx)
		if err != nil {
			return nil, err
		}
		return apenasAtivos(todos), nil
	}

	doUsuario, err := teams.ListByUser(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	papeis, err := members.ListRolesByUser(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}

	geridos := make([]domain.Team, 0, len(doUsuario))
	for _, time := range apenasAtivos(doUsuario) {
		if papeis[time.ID].IsManager() {
			geridos = append(geridos, time)
		}
	}
	return geridos, nil
}

func apenasAtivos(times []domain.Team) []domain.Team {
	ativos := make([]domain.Team, 0, len(times))
	for _, time := range times {
		if !time.IsArchived() {
			ativos = append(ativos, time)
		}
	}
	return ativos
}

// dadosDoRadar são as três listas que as duas visões do Radar produzem.
type dadosDoRadar struct {
	linhas      []MembroDoRadar
	pendentes   []MembroPendente
	respondidos []domain.MotivatorRanking
}

// radarDeMembros converte um conjunto de membros JÁ FILTRADO nas listas do
// Radar. Vive separado porque a visão de um time e a consolidada divergem só na
// escolha de quem entra — daí para frente, a conta é a mesma.
//
// nomeDoTime pode ser nil: na visão de um time só, a coluna de time não existe.
func (uc *TeamUseCase) radarDeMembros(
	ctx context.Context,
	membros []domain.TeamMemberView,
	nomeDoTime map[uuid.UUID]string,
	agora time.Time,
) (*dadosDoRadar, error) {
	ids := make([]uuid.UUID, 0, len(membros))
	for _, membro := range membros {
		ids = append(ids, membro.UserID)
	}

	rankings, err := uc.motivators.FindByUsers(ctx, ids)
	if err != nil {
		return nil, err
	}

	dados := &dadosDoRadar{
		linhas:      make([]MembroDoRadar, 0, len(membros)),
		pendentes:   make([]MembroPendente, 0, len(membros)),
		respondidos: make([]domain.MotivatorRanking, 0, len(membros)),
	}

	for _, membro := range membros {
		linha := MembroDoRadar{
			UserID:      membro.UserID,
			Nome:        membro.UserName,
			NomeDoTime:  nomeDoTime[membro.TeamID],
			PapelNoTime: membro.Role,
		}

		ranking, respondeu := rankings[membro.UserID]
		if !respondeu || !ranking.Preenchido() {
			dados.pendentes = append(dados.pendentes, MembroPendente{
				UserID: membro.UserID,
				Nome:   membro.UserName,
			})
			// Entra no mapa de calor mesmo sem resposta: a linha vazia mostra
			// quem falta sem precisar cruzar com outra lista.
			dados.linhas = append(dados.linhas, linha)
			continue
		}

		dados.respondidos = append(dados.respondidos, *ranking)

		posicoes := make(map[domain.Motivator]int, len(ranking.Ordem))
		for indice, motivador := range ranking.Ordem {
			posicoes[motivador] = indice + 1
		}
		dias, _ := ranking.DiasDesdeResposta(agora)

		linha.Respondeu = true
		linha.Posicoes = posicoes
		linha.DiasDesdeResposta = dias
		linha.PrecisaRevisar = ranking.PrecisaRevisar(agora)
		dados.linhas = append(dados.linhas, linha)

		if linha.PrecisaRevisar {
			dados.pendentes = append(dados.pendentes, MembroPendente{
				UserID:            membro.UserID,
				Nome:              membro.UserName,
				Respondeu:         true,
				DiasDesdeResposta: dias,
			})
		}
	}

	return dados, nil
}

// --- helpers ---

func (uc *TeamUseCase) loadTeam(ctx context.Context, teamID uuid.UUID) (*domain.Team, error) {
	team, err := uc.teams.FindByID(ctx, teamID)
	if err != nil {
		if domain.IsNotFound(err) {
			return nil, domain.NotFound("time não encontrado")
		}
		return nil, err
	}
	return team, nil
}

func (uc *TeamUseCase) loadActiveTeam(ctx context.Context, teamID uuid.UUID) (*domain.Team, error) {
	team, err := uc.loadTeam(ctx, teamID)
	if err != nil {
		return nil, err
	}
	if team.IsArchived() {
		return nil, domain.Conflict("o time está arquivado e não aceita alterações")
	}
	return team, nil
}

func (uc *TeamUseCase) loadUser(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	user, err := uc.users.FindByID(ctx, userID)
	if err != nil {
		if domain.IsNotFound(err) {
			return nil, domain.NotFound("usuário não encontrado")
		}
		return nil, err
	}
	return user, nil
}

// findMember devolve (nil, nil) quando o usuário não é membro do time.
func (uc *TeamUseCase) findMember(ctx context.Context, teamID, userID uuid.UUID) (*domain.TeamMember, error) {
	member, err := uc.members.FindByTeamAndUser(ctx, teamID, userID)
	if err != nil {
		if domain.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return member, nil
}

// requireTeamAccess libera leitura para Admin e para qualquer membro do time.
func (uc *TeamUseCase) requireTeamAccess(ctx context.Context, actor domain.Actor, teamID uuid.UUID) error {
	if actor.IsAdmin() {
		return nil
	}
	member, err := uc.findMember(ctx, teamID, actor.UserID)
	if err != nil {
		return err
	}
	if member == nil {
		return domain.Forbidden("você não é membro deste time")
	}
	return nil
}

// requireTeamManager implementa a Regra de Negócio 2: apenas os Gestores do
// próprio time (ou um Admin global) podem administrar o time e seus membros.
func (uc *TeamUseCase) requireTeamManager(ctx context.Context, actor domain.Actor, teamID uuid.UUID) error {
	if actor.IsAdmin() {
		return nil
	}
	member, err := uc.findMember(ctx, teamID, actor.UserID)
	if err != nil {
		return err
	}
	if member == nil {
		return domain.Forbidden("você não é membro deste time")
	}
	if !member.Role.IsManager() {
		return domain.Forbidden("apenas os Gestores do próprio time podem executar esta ação")
	}
	return nil
}

// assertNoSupportManager garante o limite de 1 Gestor de Apoio por time (RN1).
func (uc *TeamUseCase) assertNoSupportManager(ctx context.Context, teamID uuid.UUID) error {
	_, err := uc.members.FindByTeamAndRole(ctx, teamID, domain.TeamRoleGestorApoio)
	if err != nil {
		if domain.IsNotFound(err) {
			return nil
		}
		return err
	}
	return domain.Conflict("o time já possui um Gestor de Apoio")
}

// assertCanBePrincipal garante que apenas usuários com papel global de Gestor
// (ou Admin) e com acesso ativo exerçam a gestão de um time.
func (uc *TeamUseCase) assertCanBePrincipal(ctx context.Context, userID uuid.UUID) error {
	user, err := uc.loadUser(ctx, userID)
	if err != nil {
		return err
	}
	if user.Role != domain.RoleGestor && user.Role != domain.RoleAdmin {
		return domain.Validation("apenas usuários com papel global de Gestor ou Admin podem gerir um time")
	}
	// Contrapartida da inativação: quem não tem acesso não pode liderar time.
	if !user.IsActive() {
		return domain.Conflict("%s está com o acesso inativo e não pode gerir um time", user.Name)
	}
	return nil
}
