package usecase

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/db1group/synergy/apps/api/internal/domain"
)

// fakeStore é a "base de dados" em memória compartilhada pelos repositórios fake.
// Os Find* seguem a convenção do domínio: devolvem erro NotFound quando não acham.
// Os getters devolvem cópias, para que os casos de uso só consigam persistir
// alterações chamando explicitamente Update/Add/Remove.
type fakeStore struct {
	users      map[uuid.UUID]*domain.User
	profiles   map[uuid.UUID]*domain.Profile
	teams      map[uuid.UUID]*domain.Team
	members    []*domain.TeamMember
	motivators map[uuid.UUID]*domain.MotivatorRanking
	brackets   map[uuid.UUID]*domain.BracketSession
	apiTokens  map[uuid.UUID]*domain.ApiToken
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		users:      map[uuid.UUID]*domain.User{},
		profiles:   map[uuid.UUID]*domain.Profile{},
		teams:      map[uuid.UUID]*domain.Team{},
		motivators: map[uuid.UUID]*domain.MotivatorRanking{},
		brackets:   map[uuid.UUID]*domain.BracketSession{},
		apiTokens:  map[uuid.UUID]*domain.ApiToken{},
	}
}

// --- UserRepository ---

type fakeUserRepo struct{ store *fakeStore }

func (r fakeUserRepo) Create(_ context.Context, user *domain.User, profile *domain.Profile) error {
	copyUser := *user
	r.store.users[user.ID] = &copyUser
	if profile != nil {
		copyProfile := *profile
		r.store.profiles[profile.UserID] = &copyProfile
	}
	return nil
}

func (r fakeUserRepo) FindByID(_ context.Context, id uuid.UUID) (*domain.User, error) {
	user, ok := r.store.users[id]
	if !ok {
		return nil, domain.NotFound("usuário não encontrado")
	}
	copyUser := *user
	return &copyUser, nil
}

func (r fakeUserRepo) FindByEmail(_ context.Context, email string) (*domain.User, error) {
	for _, user := range r.store.users {
		if strings.EqualFold(user.Email, email) {
			copyUser := *user
			return &copyUser, nil
		}
	}
	return nil, domain.NotFound("usuário não encontrado")
}

func (r fakeUserRepo) FindByMicrosoftOID(_ context.Context, oid string) (*domain.User, error) {
	if oid == "" {
		return nil, domain.NotFound("usuário não encontrado")
	}
	for _, user := range r.store.users {
		if user.MicrosoftOID == oid {
			copyUser := *user
			return &copyUser, nil
		}
	}
	return nil, domain.NotFound("usuário não encontrado")
}

// LinkMicrosoftOID imita a restrição UNIQUE do banco: dois usuários do Synergy
// não podem apontar para a mesma conta do Entra.
func (r fakeUserRepo) LinkMicrosoftOID(_ context.Context, id uuid.UUID, oid string) error {
	for outroID, user := range r.store.users {
		if outroID != id && user.MicrosoftOID == oid {
			return domain.Conflict("esta conta Microsoft já está vinculada a outro usuário")
		}
	}
	user, ok := r.store.users[id]
	if !ok {
		return domain.NotFound("usuário não encontrado")
	}
	user.MicrosoftOID = oid
	return nil
}

func (r fakeUserRepo) UpdateName(_ context.Context, id uuid.UUID, name string) error {
	user, ok := r.store.users[id]
	if !ok {
		return domain.NotFound("usuário não encontrado")
	}
	user.Name = name
	return nil
}

func (r fakeUserRepo) UpdatePassword(_ context.Context, id uuid.UUID, passwordHash string) error {
	user, ok := r.store.users[id]
	if !ok {
		return domain.NotFound("usuário não encontrado")
	}
	user.PasswordHash = passwordHash
	return nil
}

func (r fakeUserRepo) UpdateStatus(_ context.Context, id uuid.UUID, status domain.UserStatus) error {
	user, ok := r.store.users[id]
	if !ok {
		return domain.NotFound("usuário não encontrado")
	}
	user.Status = status
	return nil
}

func (r fakeUserRepo) UpdateRole(_ context.Context, id uuid.UUID, role domain.Role) error {
	user, ok := r.store.users[id]
	if !ok {
		return domain.NotFound("usuário não encontrado")
	}
	user.Role = role
	return nil
}

func (r fakeUserRepo) List(_ context.Context) ([]domain.User, error) {
	out := make([]domain.User, 0, len(r.store.users))
	for _, user := range r.store.users {
		out = append(out, *user)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// --- ProfileRepository ---

type fakeProfileRepo struct{ store *fakeStore }

func (r fakeProfileRepo) FindByUserID(_ context.Context, userID uuid.UUID) (*domain.Profile, error) {
	profile, ok := r.store.profiles[userID]
	if !ok {
		return nil, domain.NotFound("perfil não encontrado")
	}
	copyProfile := *profile
	return &copyProfile, nil
}

func (r fakeProfileRepo) UpdatePersonalInfo(_ context.Context, userID uuid.UUID, info domain.PersonalInfo) error {
	profile, ok := r.store.profiles[userID]
	if !ok {
		return domain.NotFound("perfil não encontrado")
	}
	profile.Hobby = info.Hobby
	profile.FavoriteSong = info.FavoriteSong
	profile.FavoriteArtist = info.FavoriteArtist
	return nil
}

// ListPersonalMap reproduz a consulta do Postgres: só usuários ativos, uma
// linha por vínculo, ordenado por nome.
func (r fakeProfileRepo) ListPersonalMap(_ context.Context, teamIDs []uuid.UUID) ([]domain.PersonalMapEntry, error) {
	pedidos := map[uuid.UUID]bool{}
	for _, id := range teamIDs {
		pedidos[id] = true
	}

	out := []domain.PersonalMapEntry{}
	for _, member := range r.store.members {
		if !pedidos[member.TeamID] {
			continue
		}
		user, ok := r.store.users[member.UserID]
		if !ok || !user.IsActive() {
			continue
		}
		entry := domain.PersonalMapEntry{TeamID: member.TeamID, UserID: user.ID, UserName: user.Name}
		if profile, ok := r.store.profiles[user.ID]; ok {
			entry.Hobby = profile.Hobby
			entry.FavoriteSong = profile.FavoriteSong
			entry.FavoriteArtist = profile.FavoriteArtist
		}
		out = append(out, entry)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].UserName < out[j].UserName })
	return out, nil
}

// --- MotivatorRepository ---

type fakeMotivatorRepo struct{ store *fakeStore }

func (r fakeMotivatorRepo) FindByUserID(_ context.Context, userID uuid.UUID) (*domain.MotivatorRanking, error) {
	ranking, ok := r.store.motivators[userID]
	if !ok {
		// Quem nunca preencheu recebe ranking vazio, não erro.
		return &domain.MotivatorRanking{Ordem: []domain.Motivator{}}, nil
	}
	copia := *ranking
	copia.Ordem = append([]domain.Motivator{}, ranking.Ordem...)
	return &copia, nil
}

func (r fakeMotivatorRepo) FindByUsers(
	_ context.Context,
	userIDs []uuid.UUID,
) (map[uuid.UUID]*domain.MotivatorRanking, error) {
	resultado := map[uuid.UUID]*domain.MotivatorRanking{}
	for _, id := range userIDs {
		if ranking, ok := r.store.motivators[id]; ok {
			copia := *ranking
			copia.Ordem = append([]domain.Motivator{}, ranking.Ordem...)
			resultado[id] = &copia
		}
	}
	return resultado, nil
}

func (r fakeMotivatorRepo) Replace(_ context.Context, userID uuid.UUID, ordem []domain.Motivator) error {
	r.store.motivators[userID] = &domain.MotivatorRanking{
		Ordem:     append([]domain.Motivator{}, ordem...),
		UpdatedAt: time.Now().UTC(),
	}
	return nil
}

// --- TeamRepository ---

type fakeTeamRepo struct{ store *fakeStore }

// Create grava time + Gestor Principal juntos, como a transação do Postgres faz.
func (r fakeTeamRepo) Create(_ context.Context, team *domain.Team, principal *domain.TeamMember) error {
	copyTeam := *team
	r.store.teams[team.ID] = &copyTeam
	copyMember := *principal
	r.store.members = append(r.store.members, &copyMember)
	return nil
}

func (r fakeTeamRepo) Update(_ context.Context, team *domain.Team) error {
	if _, ok := r.store.teams[team.ID]; !ok {
		return domain.NotFound("time não encontrado")
	}
	copyTeam := *team
	r.store.teams[team.ID] = &copyTeam
	return nil
}

func (r fakeTeamRepo) FindByID(_ context.Context, id uuid.UUID) (*domain.Team, error) {
	team, ok := r.store.teams[id]
	if !ok {
		return nil, domain.NotFound("time não encontrado")
	}
	copyTeam := *team
	return &copyTeam, nil
}

func (r fakeTeamRepo) List(_ context.Context) ([]domain.Team, error) {
	out := make([]domain.Team, 0, len(r.store.teams))
	for _, team := range r.store.teams {
		out = append(out, *team)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (r fakeTeamRepo) ListByUser(_ context.Context, userID uuid.UUID) ([]domain.Team, error) {
	out := []domain.Team{}
	for _, member := range r.store.members {
		if member.UserID != userID {
			continue
		}
		if team, ok := r.store.teams[member.TeamID]; ok {
			out = append(out, *team)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// --- TeamMemberRepository ---

type fakeMemberRepo struct{ store *fakeStore }

func (r fakeMemberRepo) Add(_ context.Context, member *domain.TeamMember) error {
	copyMember := *member
	r.store.members = append(r.store.members, &copyMember)
	return nil
}

func (r fakeMemberRepo) FindByTeamAndUser(_ context.Context, teamID, userID uuid.UUID) (*domain.TeamMember, error) {
	for _, member := range r.store.members {
		if member.TeamID == teamID && member.UserID == userID {
			copyMember := *member
			return &copyMember, nil
		}
	}
	return nil, domain.NotFound("membro não encontrado")
}

func (r fakeMemberRepo) FindByTeamAndRole(_ context.Context, teamID uuid.UUID, role domain.TeamRole) (*domain.TeamMember, error) {
	for _, member := range r.store.members {
		if member.TeamID == teamID && member.Role == role {
			copyMember := *member
			return &copyMember, nil
		}
	}
	return nil, domain.NotFound("membro não encontrado")
}

func (r fakeMemberRepo) ListByTeam(_ context.Context, teamID uuid.UUID) ([]domain.TeamMemberView, error) {
	out := []domain.TeamMemberView{}
	for _, member := range r.store.members {
		if member.TeamID != teamID {
			continue
		}
		view := domain.TeamMemberView{TeamMember: *member}
		if user, ok := r.store.users[member.UserID]; ok {
			view.UserName = user.Name
			view.UserEmail = user.Email
		}
		out = append(out, view)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UserName < out[j].UserName })
	return out, nil
}

func (r fakeMemberRepo) UpdateRole(_ context.Context, teamID, userID uuid.UUID, role domain.TeamRole) error {
	for _, member := range r.store.members {
		if member.TeamID == teamID && member.UserID == userID {
			member.Role = role
			return nil
		}
	}
	return domain.NotFound("membro não encontrado")
}

func (r fakeMemberRepo) Remove(_ context.Context, teamID, userID uuid.UUID) error {
	for i, member := range r.store.members {
		if member.TeamID == teamID && member.UserID == userID {
			r.store.members = append(r.store.members[:i], r.store.members[i+1:]...)
			return nil
		}
	}
	return domain.NotFound("membro não encontrado")
}

func (r fakeMemberRepo) LeadsActiveTeam(_ context.Context, userID uuid.UUID) (bool, error) {
	for _, member := range r.store.members {
		if member.UserID != userID || member.Role != domain.TeamRoleGestorPrincipal {
			continue
		}
		if team, ok := r.store.teams[member.TeamID]; ok && !team.IsArchived() {
			return true, nil
		}
	}
	return false, nil
}

func (r fakeMemberRepo) ListRolesByUser(
	_ context.Context,
	userID uuid.UUID,
) (map[uuid.UUID]domain.TeamRole, error) {
	papeis := map[uuid.UUID]domain.TeamRole{}
	for _, member := range r.store.members {
		if member.UserID == userID {
			papeis[member.TeamID] = member.Role
		}
	}
	return papeis, nil
}

func (r fakeMemberRepo) ManagesActiveTeam(_ context.Context, userID uuid.UUID) (bool, error) {
	for _, member := range r.store.members {
		if member.UserID != userID || !member.Role.IsManager() {
			continue
		}
		if team, ok := r.store.teams[member.TeamID]; ok && !team.IsArchived() {
			return true, nil
		}
	}
	return false, nil
}

func (r fakeMemberRepo) TransferPrincipal(ctx context.Context, teamID, fromUserID, toUserID uuid.UUID) error {
	if err := r.UpdateRole(ctx, teamID, fromUserID, domain.TeamRoleColaborador); err != nil {
		return err
	}
	return r.UpdateRole(ctx, teamID, toUserID, domain.TeamRoleGestorPrincipal)
}

// --- harness de teste ---

type harness struct {
	t          *testing.T
	store      *fakeStore
	teams      *TeamUseCase
	auth       *AuthUseCase
	motivators *MotivatorUseCase
	mapa       *PersonalMapUseCase
	brackets   *BracketUseCase
	apiTokens  *ApiTokenUseCase
	export     *ExportUseCase
	members    fakeMemberRepo
	// microsoft é ponteiro para os testes registrarem identidades depois de o
	// caso de uso já estar montado.
	microsoft *stubMicrosoft
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	store := newFakeStore()
	users := fakeUserRepo{store: store}
	profiles := fakeProfileRepo{store: store}
	teams := fakeTeamRepo{store: store}
	members := fakeMemberRepo{store: store}
	microsoft := &stubMicrosoft{identidades: map[string]domain.MicrosoftIdentity{}}

	return &harness{
		t:          t,
		store:      store,
		teams:      NewTeamUseCase(teams, members, users, fakeMotivatorRepo{store: store}),
		auth:       NewAuthUseCase(users, profiles, members, stubHasher{}, stubTokens{}, microsoft),
		motivators: NewMotivatorUseCase(fakeMotivatorRepo{store: store}),
		mapa:       NewPersonalMapUseCase(teams, members, profiles),
		brackets:   NewBracketUseCase(fakeBracketRepo{store: store}, teams, members),
		apiTokens:  NewApiTokenUseCase(fakeApiTokenRepo{store: store}, users, &stubAPITokens{}),
		export:     NewExportUseCase(teams, members, users, profiles, fakeMotivatorRepo{store: store}),
		members:    members,
		microsoft:  microsoft,
	}
}

// authSemSSO monta um AuthUseCase sem validador da Microsoft, reproduzindo o
// ambiente em que as variáveis do Entra não foram configuradas.
func (h *harness) authSemSSO() *AuthUseCase {
	h.t.Helper()
	return NewAuthUseCase(
		fakeUserRepo{store: h.store},
		fakeProfileRepo{store: h.store},
		fakeMemberRepo{store: h.store},
		stubHasher{},
		stubTokens{},
		nil,
	)
}

// vincularMicrosoft registra a identidade que o token cru representa e devolve
// o token, para o teste ler como uma chamada só.
func (h *harness) vincularMicrosoft(token, oid, email string) MicrosoftLogin {
	h.t.Helper()
	h.microsoft.identidades[token] = domain.MicrosoftIdentity{ObjectID: oid, Email: email}
	return codigoMicrosoft(token)
}

// codigoMicrosoft monta o retorno do navegador; o stub identifica a pessoa
// pelo código.
func codigoMicrosoft(code string) MicrosoftLogin {
	return MicrosoftLogin{Code: code, CodeVerifier: "verifier", RedirectURI: "http://localhost:5173"}
}

// senhaPadrao é usada pelos usuários criados sem senha explícita.
const senhaPadrao = "senha-de-teste"

// newUser cria um usuário (com perfil e senha padrão) e devolve o Actor.
func (h *harness) newUser(name string, role domain.Role) domain.Actor {
	h.t.Helper()
	return h.newUserComSenha(name, role, senhaPadrao)
}

// newUserComSenha permite testar os fluxos de autenticação e troca de senha.
func (h *harness) newUserComSenha(name string, role domain.Role, senha string) domain.Actor {
	h.t.Helper()
	id := uuid.New()

	hash, err := stubHasher{}.Hash(senha)
	if err != nil {
		h.t.Fatalf("newUserComSenha(%q): %v", name, err)
	}

	h.store.users[id] = &domain.User{
		ID:           id,
		Name:         name,
		Email:        strings.ToLower(name) + "@synergy.dev",
		PasswordHash: hash,
		Role:         role,
		Status:       domain.UserStatusActive,
	}
	h.store.profiles[id] = &domain.Profile{
		ID:     uuid.New(),
		UserID: id,
		XP:     0,
		Level:  1,
	}

	return domain.Actor{UserID: id, Role: role}
}

// newTeam cria um time ativo liderado pelo gestor informado.
func (h *harness) newTeam(name string, principal domain.Actor) *domain.Team {
	h.t.Helper()
	team, err := h.teams.Create(context.Background(), principal, CreateTeamInput{Name: name})
	if err != nil {
		h.t.Fatalf("newTeam(%q): erro inesperado: %v", name, err)
	}
	return team
}

// roleOf devolve o papel do usuário dentro do time (ou string vazia se não for membro).
func (h *harness) roleOf(teamID, userID uuid.UUID) domain.TeamRole {
	h.t.Helper()
	member, err := h.members.FindByTeamAndUser(context.Background(), teamID, userID)
	if err != nil {
		return ""
	}
	return member.Role
}

// countRole conta quantos membros do time têm o papel informado.
func (h *harness) countRole(teamID uuid.UUID, role domain.TeamRole) int {
	h.t.Helper()
	count := 0
	for _, member := range h.store.members {
		if member.TeamID == teamID && member.Role == role {
			count++
		}
	}
	return count
}

type stubHasher struct{}

func (stubHasher) Hash(plain string) (string, error) { return "hash:" + plain, nil }

func (stubHasher) Compare(hash, plain string) error {
	if hash != "hash:"+plain {
		return domain.Unauthorized("senha inválida")
	}
	return nil
}

type stubTokens struct{}

func (stubTokens) Issue(user *domain.User) (string, time.Time, error) {
	return "token:" + user.ID.String(), time.Now().Add(time.Hour), nil
}

// stubMicrosoft faz o papel do validador de ID token. O caso de uso é testado a
// partir de uma identidade JÁ validada — assinatura, audience e tenant são
// responsabilidade de internal/auth, testada lá com chave RSA de verdade.
type stubMicrosoft struct {
	// identidades mapeia o código de autorização para a identidade que ele representa.
	identidades map[string]domain.MicrosoftIdentity
	// erro, quando presente, é devolvido para qualquer token.
	erro error
}

func (s stubMicrosoft) ExchangeCode(_ context.Context, idToken, _, _ string) (*domain.MicrosoftIdentity, error) {
	if s.erro != nil {
		return nil, s.erro
	}
	identidade, ok := s.identidades[idToken]
	if !ok {
		return nil, domain.Unauthorized("o login com a Microsoft não pôde ser validado")
	}
	return &identidade, nil
}

// requireCode falha o teste se o erro não for um erro de domínio com o código esperado.
func requireCode(t *testing.T, err error, want domain.ErrorCode) {
	t.Helper()
	if err == nil {
		t.Fatalf("esperava erro com código %s, mas não houve erro", want)
	}
	if got := domain.CodeOf(err); got != want {
		t.Fatalf("esperava código %s, obtive %s (erro: %v)", want, got, err)
	}
}

func requireNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
}

// --- BracketRepository ---

type fakeBracketRepo struct{ store *fakeStore }

func copiarChave(session *domain.BracketSession) domain.BracketSession {
	copia := *session
	copia.Opcoes = append([]string{}, session.Opcoes...)
	copia.TeamIDs = append([]uuid.UUID{}, session.TeamIDs...)
	copia.Escolhas = make(map[string]string, len(session.Escolhas))
	for chave, valor := range session.Escolhas {
		copia.Escolhas[chave] = valor
	}
	if session.FinishedAt != nil {
		momento := *session.FinishedAt
		copia.FinishedAt = &momento
	}
	return copia
}

func (r fakeBracketRepo) Create(_ context.Context, session *domain.BracketSession) error {
	if session.CreatedAt.IsZero() {
		session.CreatedAt = time.Now().UTC()
	}
	session.UpdatedAt = session.CreatedAt
	if user, ok := r.store.users[session.CreatedBy]; ok {
		session.CreatorName = user.Name
	}
	copia := copiarChave(session)
	r.store.brackets[session.ID] = &copia
	return nil
}

func (r fakeBracketRepo) FindByID(_ context.Context, id uuid.UUID) (*domain.BracketSession, error) {
	session, ok := r.store.brackets[id]
	if !ok {
		return nil, domain.NotFound("chave não encontrada")
	}
	copia := copiarChave(session)
	return &copia, nil
}

func (r fakeBracketRepo) FindOpenByCreator(_ context.Context, userID uuid.UUID) (*domain.BracketSession, error) {
	var maisRecente *domain.BracketSession
	for _, session := range r.store.brackets {
		if session.CreatedBy != userID || session.Concluida() {
			continue
		}
		if maisRecente == nil || session.UpdatedAt.After(maisRecente.UpdatedAt) {
			maisRecente = session
		}
	}
	if maisRecente == nil {
		return nil, domain.NotFound("nenhuma chave aberta")
	}
	copia := copiarChave(maisRecente)
	return &copia, nil
}

func (r fakeBracketRepo) UpdateResult(_ context.Context, session *domain.BracketSession) error {
	atual, ok := r.store.brackets[session.ID]
	if !ok {
		return domain.NotFound("chave não encontrada")
	}
	copia := copiarChave(session)
	copia.CreatedAt = atual.CreatedAt
	r.store.brackets[session.ID] = &copia
	return nil
}

func (r fakeBracketRepo) ListByTeams(_ context.Context, teamIDs []uuid.UUID, desde time.Time) ([]domain.BracketSession, error) {
	pedidos := map[uuid.UUID]bool{}
	for _, id := range teamIDs {
		pedidos[id] = true
	}
	out := []domain.BracketSession{}
	for _, session := range r.store.brackets {
		if session.CreatedAt.Before(desde) {
			continue
		}
		for _, id := range session.TeamIDs {
			if pedidos[id] {
				out = append(out, copiarChave(session))
				break
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

// --- ApiTokenRepository ---

type fakeApiTokenRepo struct{ store *fakeStore }

func (r fakeApiTokenRepo) Create(_ context.Context, token *domain.ApiToken) error {
	copia := *token
	copia.CreatedAt = time.Now().UTC()
	token.CreatedAt = copia.CreatedAt
	r.store.apiTokens[token.ID] = &copia
	return nil
}

func (r fakeApiTokenRepo) ListByUser(_ context.Context, userID uuid.UUID) ([]domain.ApiToken, error) {
	tokens := []domain.ApiToken{}
	for _, token := range r.store.apiTokens {
		if token.UserID == userID && token.RevokedAt == nil {
			tokens = append(tokens, *token)
		}
	}
	sort.Slice(tokens, func(i, j int) bool { return tokens[i].CreatedAt.After(tokens[j].CreatedAt) })
	return tokens, nil
}

func (r fakeApiTokenRepo) FindByHash(_ context.Context, hash []byte) (*domain.ApiToken, error) {
	for _, token := range r.store.apiTokens {
		if string(token.Hash) == string(hash) {
			copia := *token
			return &copia, nil
		}
	}
	return nil, domain.NotFound("token não encontrado")
}

func (r fakeApiTokenRepo) Revoke(_ context.Context, userID, tokenID uuid.UUID, agora time.Time) error {
	token, ok := r.store.apiTokens[tokenID]
	if !ok || token.UserID != userID || token.RevokedAt != nil {
		return domain.NotFound("token não encontrado")
	}
	token.RevokedAt = &agora
	return nil
}

func (r fakeApiTokenRepo) TouchLastUsed(_ context.Context, tokenID uuid.UUID, agora time.Time) error {
	if token, ok := r.store.apiTokens[tokenID]; ok {
		token.LastUsedAt = &agora
	}
	return nil
}

// stubAPITokens gera segredos previsíveis; o "hash" é o próprio texto com um
// marcador, o bastante para o caso de uso não guardar o segredo em claro.
type stubAPITokens struct{ gerados int }

func (s *stubAPITokens) Generate() (string, []byte, error) {
	s.gerados++
	token := fmt.Sprintf("%ssegredo-de-teste-%03d", domain.PrefixoDoTokenDeAPI, s.gerados)
	return token, s.Hash(token), nil
}

func (s *stubAPITokens) Hash(token string) []byte { return []byte("hash:" + token) }
