package handler

import (
	"time"

	"github.com/google/uuid"

	"github.com/db1group/synergy/apps/api/internal/domain"
	"github.com/db1group/synergy/apps/api/internal/usecase"
)

// --- Requests ---

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// loginMicrosoftRequest é o que o navegador traz da volta do login da
// Microsoft. O secret do app fica só na API, que faz a troca do código.
type loginMicrosoftRequest struct {
	Code         string `json:"code"`
	CodeVerifier string `json:"codeVerifier"`
	RedirectURI  string `json:"redirectUri"`
}

type updateMeRequest struct {
	Name  string `json:"name"`
	Hobby string `json:"hobby"`
	// Ausentes no JSON = manter o que está gravado (ver usecase.UpdateMeInput).
	FavoriteSong   *string `json:"favoriteSong"`
	FavoriteArtist *string `json:"favoriteArtist"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

type createUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
	Hobby    string `json:"hobby"`
}

type createTeamRequest struct {
	Name            string `json:"name"`
	PrincipalUserID string `json:"principalUserId"`
}

type updateTeamRequest struct {
	Name string `json:"name"`
}

type addMemberRequest struct {
	UserID string `json:"userId"`
	Role   string `json:"role"`
}

type changeMemberRoleRequest struct {
	Role string `json:"role"`
}

type transferPrincipalRequest struct {
	UserID string `json:"userId"`
}

// --- Responses ---

type setUserStatusRequest struct {
	Status string `json:"status"`
}

type setUserRoleRequest struct {
	Role string `json:"role"`
}

type resetPasswordRequest struct {
	NewPassword string `json:"newPassword"`
}

type saveMotivatorsRequest struct {
	// Order traz os dez motivadores, da maior para a menor prioridade.
	Order []string `json:"order"`
}

type userResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

type profileResponse struct {
	Hobby          string `json:"hobby"`
	FavoriteSong   string `json:"favoriteSong"`
	FavoriteArtist string `json:"favoriteArtist"`
	XP             int    `json:"xp"`
	Level          int    `json:"level"`
}

// personalMapTeamResponse é a referência mínima a um time no Personal Map.
type personalMapTeamResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// personalMapPersonResponse é o card de uma pessoa. Sem e-mail nem papel: esta
// resposta chega a qualquer colega de time (PRD seção 3.2.6).
type personalMapPersonResponse struct {
	UserID         string                    `json:"userId"`
	Name           string                    `json:"name"`
	Hobby          string                    `json:"hobby"`
	FavoriteSong   string                    `json:"favoriteSong"`
	FavoriteArtist string                    `json:"favoriteArtist"`
	Teams          []personalMapTeamResponse `json:"teams"`
}

type personalMapResponse struct {
	Teams  []personalMapTeamResponse   `json:"teams"`
	People []personalMapPersonResponse `json:"people"`
}

type meResponse struct {
	User    userResponse    `json:"user"`
	Profile profileResponse `json:"profile"`
}

type loginResponse struct {
	Token     string       `json:"token"`
	ExpiresAt time.Time    `json:"expiresAt"`
	User      userResponse `json:"user"`
}

type teamResponse struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
	// MyRole é o papel de quem fez a requisição neste time. Ausente quando não
	// é membro — possível para o Admin, que enxerga todos os times.
	MyRole    string    `json:"myRole,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type memberResponse struct {
	UserID string `json:"userId"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Role   string `json:"role"`
}

type motivatorRankingResponse struct {
	Order []string `json:"order"`
	// Answered é false para quem nunca respondeu — nesse caso a ordem devolvida
	// é a canônica, apenas como ponto de partida para a tela.
	Answered  bool       `json:"answered"`
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Contadores da regra de revisão. Calculados aqui, e não no frontend, para
	// que o período de 90 dias tenha uma única fonte da verdade.
	DaysSinceAnswer  *int `json:"daysSinceAnswer,omitempty"`
	DaysUntilReview  *int `json:"daysUntilReview,omitempty"`
	ReviewPeriodDays int  `json:"reviewPeriodDays"`
	NeedsReview      bool `json:"needsReview"`
}

type motivatorScoreResponse struct {
	Motivator string  `json:"motivator"`
	Score     float64 `json:"score"`
	// AveragePosition é a colocação média (1 = topo).
	AveragePosition float64 `json:"averagePosition"`
	// TopCount é quantas pessoas do time colocaram no próprio top 3.
	TopCount int `json:"topCount"`
}

type pendingMemberResponse struct {
	UserID string `json:"userId"`
	Name   string `json:"name"`
	// Answered false = nunca respondeu; true = respondeu mas venceu a revisão.
	Answered        bool `json:"answered"`
	DaysSinceAnswer int  `json:"daysSinceAnswer,omitempty"`
}

// radarMemberResponse é a linha de uma pessoa no mapa de calor individual.
type radarMemberResponse struct {
	UserID string `json:"userId"`
	Name   string `json:"name"`
	// TeamName só aparece na visão consolidada, onde a tabela mistura times.
	TeamName string `json:"teamName,omitempty"`
	TeamRole string `json:"teamRole"`
	Answered bool   `json:"answered"`
	// Positions mapeia motivador -> colocação (1 a 10). Vazio se não respondeu.
	Positions       map[string]int `json:"positions,omitempty"`
	DaysSinceAnswer int            `json:"daysSinceAnswer,omitempty"`
	NeedsReview     bool           `json:"needsReview"`
}

type teamMotivatorsResponse struct {
	Team             teamResponse             `json:"team"`
	MembersTotal     int                      `json:"membersTotal"`
	MembersAnswered  int                      `json:"membersAnswered"`
	ReviewPeriodDays int                      `json:"reviewPeriodDays"`
	Scores           []motivatorScoreResponse `json:"scores"`
	Members          []radarMemberResponse    `json:"members"`
	Pending          []pendingMemberResponse  `json:"pending"`
}

// consolidatedMotivatorsResponse é o Radar de vários times somados. Difere do
// anterior apenas no cabeçalho: `teams` no lugar de `team`.
type consolidatedMotivatorsResponse struct {
	Teams            []teamResponse           `json:"teams"`
	MembersTotal     int                      `json:"membersTotal"`
	MembersAnswered  int                      `json:"membersAnswered"`
	ReviewPeriodDays int                      `json:"reviewPeriodDays"`
	Scores           []motivatorScoreResponse `json:"scores"`
	Members          []radarMemberResponse    `json:"members"`
	Pending          []pendingMemberResponse  `json:"pending"`
}

// --- Mappers ---

func toUserResponse(user *domain.User) userResponse {
	return userResponse{
		ID:        user.ID.String(),
		Name:      user.Name,
		Email:     user.Email,
		Role:      string(user.Role),
		Status:    string(user.Status),
		CreatedAt: user.CreatedAt,
	}
}

func toUserResponses(users []domain.User) []userResponse {
	out := make([]userResponse, 0, len(users))
	for i := range users {
		out = append(out, toUserResponse(&users[i]))
	}
	return out
}

func toMeResponse(out *usecase.MeOutput) meResponse {
	return meResponse{
		User: toUserResponse(out.User),
		Profile: profileResponse{
			Hobby:          out.Profile.Hobby,
			FavoriteSong:   out.Profile.FavoriteSong,
			FavoriteArtist: out.Profile.FavoriteArtist,
			XP:             out.Profile.XP,
			Level:          out.Profile.Level,
		},
	}
}

func toPersonalMapTeams(times []domain.Team) []personalMapTeamResponse {
	out := make([]personalMapTeamResponse, 0, len(times))
	for _, time := range times {
		out = append(out, personalMapTeamResponse{ID: time.ID.String(), Name: time.Name})
	}
	return out
}

func toPersonalMapResponse(mapa *usecase.MapaDoTime) personalMapResponse {
	pessoas := make([]personalMapPersonResponse, 0, len(mapa.Pessoas))
	for _, pessoa := range mapa.Pessoas {
		pessoas = append(pessoas, personalMapPersonResponse{
			UserID:         pessoa.UserID.String(),
			Name:           pessoa.Nome,
			Hobby:          pessoa.Hobby,
			FavoriteSong:   pessoa.FavoriteSong,
			FavoriteArtist: pessoa.FavoriteArtist,
			Teams:          toPersonalMapTeams(pessoa.Times),
		})
	}
	return personalMapResponse{Teams: toPersonalMapTeams(mapa.Times), People: pessoas}
}

func toMotivatorRankingResponse(
	ranking *domain.MotivatorRanking,
	agora time.Time,
) motivatorRankingResponse {
	ordem := make([]string, 0, len(ranking.Ordem))
	for _, motivador := range ranking.Ordem {
		ordem = append(ordem, string(motivador))
	}

	resposta := motivatorRankingResponse{
		Order:            ordem,
		Answered:         ranking.Preenchido(),
		ReviewPeriodDays: domain.PeriodoRevisaoDias,
		NeedsReview:      ranking.PrecisaRevisar(agora),
	}

	if resposta.Answered {
		atualizado := ranking.UpdatedAt
		resposta.UpdatedAt = &atualizado

		if dias, ok := ranking.DiasDesdeResposta(agora); ok {
			resposta.DaysSinceAnswer = &dias
		}
		if restantes, ok := ranking.DiasParaRevisar(agora); ok {
			resposta.DaysUntilReview = &restantes
		}
	}

	return resposta
}

func toTeamMotivatorsResponse(visao *usecase.MotivatorsDoTime) teamMotivatorsResponse {
	return teamMotivatorsResponse{
		Team:             toTeamResponse(visao.Time),
		MembersTotal:     visao.TotalMembros,
		MembersAnswered:  visao.Responderam,
		ReviewPeriodDays: domain.PeriodoRevisaoDias,
		Scores:           toMotivatorScores(visao.Placar),
		Members:          toRadarMembers(visao.Membros),
		Pending:          toPendingMembers(visao.Pendentes),
	}
}

func toConsolidatedMotivatorsResponse(
	visao *usecase.MotivatorsConsolidado,
) consolidatedMotivatorsResponse {
	times := make([]teamResponse, 0, len(visao.Times))
	for i := range visao.Times {
		times = append(times, toTeamResponse(&visao.Times[i]))
	}

	return consolidatedMotivatorsResponse{
		Teams:            times,
		MembersTotal:     visao.TotalMembros,
		MembersAnswered:  visao.Responderam,
		ReviewPeriodDays: domain.PeriodoRevisaoDias,
		Scores:           toMotivatorScores(visao.Placar),
		Members:          toRadarMembers(visao.Membros),
		Pending:          toPendingMembers(visao.Pendentes),
	}
}

// As três conversões abaixo são compartilhadas pelas duas visões do Radar: o
// que muda entre elas é só o cabeçalho (um time ou vários).

func toMotivatorScores(placar []domain.MotivatorTeamScore) []motivatorScoreResponse {
	scores := make([]motivatorScoreResponse, 0, len(placar))
	for _, item := range placar {
		scores = append(scores, motivatorScoreResponse{
			Motivator:       string(item.Motivator),
			Score:           item.Score,
			AveragePosition: item.AveragePosition,
			TopCount:        item.TopCount,
		})
	}
	return scores
}

func toPendingMembers(lista []usecase.MembroPendente) []pendingMemberResponse {
	pendentes := make([]pendingMemberResponse, 0, len(lista))
	for _, membro := range lista {
		pendentes = append(pendentes, pendingMemberResponse{
			UserID:          membro.UserID.String(),
			Name:            membro.Nome,
			Answered:        membro.Respondeu,
			DaysSinceAnswer: membro.DiasDesdeResposta,
		})
	}
	return pendentes
}

func toRadarMembers(lista []usecase.MembroDoRadar) []radarMemberResponse {
	membros := make([]radarMemberResponse, 0, len(lista))
	for _, linha := range lista {
		item := radarMemberResponse{
			UserID:          linha.UserID.String(),
			Name:            linha.Nome,
			TeamName:        linha.NomeDoTime,
			TeamRole:        string(linha.PapelNoTime),
			Answered:        linha.Respondeu,
			DaysSinceAnswer: linha.DiasDesdeResposta,
			NeedsReview:     linha.PrecisaRevisar,
		}
		if len(linha.Posicoes) > 0 {
			posicoes := make(map[string]int, len(linha.Posicoes))
			for motivador, posicao := range linha.Posicoes {
				posicoes[string(motivador)] = posicao
			}
			item.Positions = posicoes
		}
		membros = append(membros, item)
	}
	return membros
}

func toTeamResponse(team *domain.Team) teamResponse {
	return teamResponse{
		ID:        team.ID.String(),
		Name:      team.Name,
		Status:    string(team.Status),
		CreatedAt: team.CreatedAt,
	}
}

func toTeamsComPapelResponse(times []usecase.TimeComPapel) []teamResponse {
	out := make([]teamResponse, 0, len(times))
	for i := range times {
		item := toTeamResponse(&times[i].Time)
		item.MyRole = string(times[i].MeuPapel)
		out = append(out, item)
	}
	return out
}

func toMemberResponses(members []domain.TeamMemberView) []memberResponse {
	out := make([]memberResponse, 0, len(members))
	for _, member := range members {
		out = append(out, memberResponse{
			UserID: member.UserID.String(),
			Name:   member.UserName,
			Email:  member.UserEmail,
			Role:   string(member.Role),
		})
	}
	return out
}

// --- Brackets (PRD seções 3.2.2 e 3.2.5) ---

type createBracketRequest struct {
	Theme string `json:"theme"`
	// Options na ordem da primeira rodada, já embaralhada pelo cliente.
	Options []string `json:"options"`
	TeamIDs []string `json:"teamIds"`
}

type saveBracketChoicesRequest struct {
	// Choices mapeia o id da partida ("r0-p0") ao vencedor escolhido.
	Choices map[string]string `json:"choices"`
}

type bracketCreatorResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type bracketResponse struct {
	ID         string                 `json:"id"`
	Theme      string                 `json:"theme"`
	Options    []string               `json:"options"`
	Choices    map[string]string      `json:"choices"`
	Champion   string                 `json:"champion,omitempty"`
	RunnerUp   string                 `json:"runnerUp,omitempty"`
	TeamIDs    []string               `json:"teamIds"`
	CreatedBy  bracketCreatorResponse `json:"createdBy"`
	CreatedAt  time.Time              `json:"createdAt"`
	UpdatedAt  time.Time              `json:"updatedAt"`
	FinishedAt *time.Time             `json:"finishedAt,omitempty"`
}

// bracketSummaryResponse é a linha do histórico: sem opções nem escolhas, que
// vêm só ao abrir a chave.
type bracketSummaryResponse struct {
	ID         string                    `json:"id"`
	Theme      string                    `json:"theme"`
	Champion   string                    `json:"champion,omitempty"`
	RunnerUp   string                    `json:"runnerUp,omitempty"`
	Teams      []personalMapTeamResponse `json:"teams"`
	CreatedBy  bracketCreatorResponse    `json:"createdBy"`
	CreatedAt  time.Time                 `json:"createdAt"`
	FinishedAt *time.Time                `json:"finishedAt,omitempty"`
}

type bracketWeekResponse struct {
	Start    time.Time `json:"start"`
	Brackets int       `json:"brackets"`
	Finished int       `json:"finished"`
}

type bracketWordResponse struct {
	Word  string `json:"word"`
	Count int    `json:"count"`
}

type bracketRecurrenceResponse struct {
	Text   string    `json:"text"`
	Count  int       `json:"count"`
	LastAt time.Time `json:"lastAt"`
}

type bracketDashboardResponse struct {
	Teams                  []personalMapTeamResponse   `json:"teams"`
	Period                 string                      `json:"period"`
	Total                  int                         `json:"total"`
	Finished               int                         `json:"finished"`
	CompletionRate         float64                     `json:"completionRate"`
	AverageDurationSeconds int64                       `json:"averageDurationSeconds"`
	LastFinished           *bracketSummaryResponse     `json:"lastFinished"`
	Weeks                  []bracketWeekResponse       `json:"weeks"`
	CloudAvailable         bool                        `json:"cloudAvailable"`
	CloudMinFinished       int                         `json:"cloudMinFinished"`
	Cloud                  []bracketWordResponse       `json:"cloud"`
	RecurringChampions     []bracketRecurrenceResponse `json:"recurringChampions"`
	RecurringThemes        []bracketRecurrenceResponse `json:"recurringThemes"`
	History                []bracketSummaryResponse    `json:"history"`
}

func toBracketResponse(session *domain.BracketSession) bracketResponse {
	teamIDs := make([]string, 0, len(session.TeamIDs))
	for _, id := range session.TeamIDs {
		teamIDs = append(teamIDs, id.String())
	}
	escolhas := session.Escolhas
	if escolhas == nil {
		escolhas = map[string]string{}
	}
	return bracketResponse{
		ID:         session.ID.String(),
		Theme:      session.Tema,
		Options:    session.Opcoes,
		Choices:    escolhas,
		Champion:   session.Campeao,
		RunnerUp:   session.Vice,
		TeamIDs:    teamIDs,
		CreatedBy:  bracketCreatorResponse{ID: session.CreatedBy.String(), Name: session.CreatorName},
		CreatedAt:  session.CreatedAt,
		UpdatedAt:  session.UpdatedAt,
		FinishedAt: session.FinishedAt,
	}
}

// toBracketSummary traz só os times do recorte: um time ligado à chave, mas
// fora do que a pessoa gere, não deve ter o nome revelado.
func toBracketSummary(session *domain.BracketSession, nomes map[uuid.UUID]string) bracketSummaryResponse {
	times := []personalMapTeamResponse{}
	for _, id := range session.TeamIDs {
		if nome, ok := nomes[id]; ok {
			times = append(times, personalMapTeamResponse{ID: id.String(), Name: nome})
		}
	}
	return bracketSummaryResponse{
		ID:         session.ID.String(),
		Theme:      session.Tema,
		Champion:   session.Campeao,
		RunnerUp:   session.Vice,
		Teams:      times,
		CreatedBy:  bracketCreatorResponse{ID: session.CreatedBy.String(), Name: session.CreatorName},
		CreatedAt:  session.CreatedAt,
		FinishedAt: session.FinishedAt,
	}
}

func toRecurrences(itens []domain.Recorrencia) []bracketRecurrenceResponse {
	out := make([]bracketRecurrenceResponse, 0, len(itens))
	for _, item := range itens {
		out = append(out, bracketRecurrenceResponse{Text: item.Texto, Count: item.Ocorrencias, LastAt: item.UltimaVez})
	}
	return out
}

func toBracketDashboardResponse(painel *usecase.PainelDoBrackets) bracketDashboardResponse {
	nomes := make(map[uuid.UUID]string, len(painel.Times))
	for _, time := range painel.Times {
		nomes[time.ID] = time.Name
	}

	semanas := make([]bracketWeekResponse, 0, len(painel.Semanas))
	for _, semana := range painel.Semanas {
		semanas = append(semanas, bracketWeekResponse{Start: semana.Inicio, Brackets: semana.Chaves, Finished: semana.Concluidas})
	}

	nuvem := make([]bracketWordResponse, 0, len(painel.Nuvem))
	for _, palavra := range painel.Nuvem {
		nuvem = append(nuvem, bracketWordResponse{Word: palavra.Palavra, Count: palavra.Ocorrencias})
	}

	historico := make([]bracketSummaryResponse, 0, len(painel.Historico))
	for i := range painel.Historico {
		historico = append(historico, toBracketSummary(&painel.Historico[i], nomes))
	}

	var ultima *bracketSummaryResponse
	if painel.UltimaConcluida != nil {
		resumo := toBracketSummary(painel.UltimaConcluida, nomes)
		ultima = &resumo
	}

	return bracketDashboardResponse{
		Teams:                  toPersonalMapTeams(painel.Times),
		Period:                 string(painel.Periodo),
		Total:                  painel.Total,
		Finished:               painel.Concluidas,
		CompletionRate:         painel.TaxaConclusao,
		AverageDurationSeconds: int64(painel.DuracaoMedia.Seconds()),
		LastFinished:           ultima,
		Weeks:                  semanas,
		CloudAvailable:         painel.NuvemDisponivel,
		CloudMinFinished:       domain.MinConcluidasParaNuvem,
		Cloud:                  nuvem,
		RecurringChampions:     toRecurrences(painel.CampeoesRecorrentes),
		RecurringThemes:        toRecurrences(painel.TemasRecorrentes),
		History:                historico,
	}
}

// --- Tokens de API e exportação (PRD seção 3.5) ---

type createApiTokenRequest struct {
	Name         string `json:"name"`
	ValidityDays int    `json:"validityDays"`
}

// apiTokenResponse nunca traz o hash nem o token: só o prefixo, para a pessoa
// reconhecer qual é qual.
type apiTokenResponse struct {
	ID         uuid.UUID  `json:"id"`
	Name       string     `json:"name"`
	Prefix     string     `json:"prefix"`
	CreatedAt  time.Time  `json:"createdAt"`
	ExpiresAt  time.Time  `json:"expiresAt"`
	LastUsedAt *time.Time `json:"lastUsedAt,omitempty"`
	Expired    bool       `json:"expired"`
}

// createdApiTokenResponse é a única resposta que leva o token em texto.
type createdApiTokenResponse struct {
	apiTokenResponse
	Token string `json:"token"`
}

func toApiTokenResponse(token domain.ApiToken, agora time.Time) apiTokenResponse {
	return apiTokenResponse{
		ID:         token.ID,
		Name:       token.Name,
		Prefix:     token.Prefix,
		CreatedAt:  token.CreatedAt,
		ExpiresAt:  token.ExpiresAt,
		LastUsedAt: token.LastUsedAt,
		Expired:    token.Expirado(agora),
	}
}

func toApiTokenResponses(tokens []domain.ApiToken, agora time.Time) []apiTokenResponse {
	saida := make([]apiTokenResponse, 0, len(tokens))
	for _, token := range tokens {
		saida = append(saida, toApiTokenResponse(token, agora))
	}
	return saida
}

type exportTeamResponse struct {
	ID           uuid.UUID       `json:"id"`
	Name         string          `json:"name"`
	MyRole       domain.TeamRole `json:"myRole,omitempty"`
	MembersCount int             `json:"membersCount"`
	CreatedAt    time.Time       `json:"createdAt"`
}

type exportTeamsResponse struct {
	GeneratedAt time.Time            `json:"generatedAt"`
	Teams       []exportTeamResponse `json:"teams"`
}

func toExportTeamsResponse(times []usecase.TimeExportado, agora time.Time) exportTeamsResponse {
	saida := exportTeamsResponse{GeneratedAt: agora.UTC(), Teams: make([]exportTeamResponse, 0, len(times))}
	for _, item := range times {
		saida.Teams = append(saida.Teams, exportTeamResponse{
			ID:           item.Time.ID,
			Name:         item.Time.Name,
			MyRole:       item.MeuPapel,
			MembersCount: item.Membros,
			CreatedAt:    item.Time.CreatedAt,
		})
	}
	return saida
}

type exportMotivatorResponse struct {
	Position    int              `json:"position"`
	Key         domain.Motivator `json:"key"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
}

type exportMotivatorsResponse struct {
	Answered        bool                      `json:"answered"`
	AnsweredAt      *time.Time                `json:"answeredAt,omitempty"`
	DaysSinceAnswer *int                      `json:"daysSinceAnswer,omitempty"`
	NeedsReview     bool                      `json:"needsReview"`
	Top3            []exportMotivatorResponse `json:"top3"`
}

// exportPersonResponse: tudo o que o gestor vê da pessoa no Synergy, menos
// credenciais (senha, vínculo com a Microsoft) e XP/nível.
type exportPersonResponse struct {
	ID             uuid.UUID                `json:"id"`
	Name           string                   `json:"name"`
	Email          string                   `json:"email"`
	GlobalRole     domain.Role              `json:"globalRole"`
	Status         domain.UserStatus        `json:"status"`
	TeamRole       domain.TeamRole          `json:"teamRole"`
	CreatedAt      time.Time                `json:"createdAt"`
	Hobby          string                   `json:"hobby"`
	FavoriteSong   string                   `json:"favoriteSong"`
	FavoriteArtist string                   `json:"favoriteArtist"`
	Motivators     exportMotivatorsResponse `json:"motivators"`
}

type exportPeopleTeamResponse struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type exportPeopleResponse struct {
	GeneratedAt time.Time                `json:"generatedAt"`
	Team        exportPeopleTeamResponse `json:"team"`
	People      []exportPersonResponse   `json:"people"`
}

func toExportPeopleResponse(team *domain.Team, pessoas []usecase.PessoaExportada, agora time.Time) exportPeopleResponse {
	saida := exportPeopleResponse{
		GeneratedAt: agora.UTC(),
		Team:        exportPeopleTeamResponse{ID: team.ID, Name: team.Name},
		People:      make([]exportPersonResponse, 0, len(pessoas)),
	}
	for _, pessoa := range pessoas {
		motivadores := exportMotivatorsResponse{
			Answered:    pessoa.Motivadores.Respondeu,
			AnsweredAt:  pessoa.Motivadores.RespondidoEm,
			NeedsReview: pessoa.Motivadores.PrecisaRevisar,
			Top3:        make([]exportMotivatorResponse, 0, len(pessoa.Motivadores.Principais)),
		}
		if pessoa.Motivadores.Respondeu {
			dias := pessoa.Motivadores.DiasDesdeResposta
			motivadores.DaysSinceAnswer = &dias
		}
		for _, principal := range pessoa.Motivadores.Principais {
			motivadores.Top3 = append(motivadores.Top3, exportMotivatorResponse{
				Position:    principal.Posicao,
				Key:         principal.Motivador,
				Name:        principal.Nome,
				Description: principal.Descricao,
			})
		}

		saida.People = append(saida.People, exportPersonResponse{
			ID:             pessoa.User.ID,
			Name:           pessoa.User.Name,
			Email:          pessoa.User.Email,
			GlobalRole:     pessoa.User.Role,
			Status:         pessoa.User.Status,
			TeamRole:       pessoa.PapelNoTime,
			CreatedAt:      pessoa.User.CreatedAt,
			Hobby:          pessoa.Hobby,
			FavoriteSong:   pessoa.FavoriteSong,
			FavoriteArtist: pessoa.FavoriteArtist,
			Motivators:     motivadores,
		})
	}
	return saida
}
