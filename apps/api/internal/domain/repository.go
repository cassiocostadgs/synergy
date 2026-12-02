package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// UserRepository abstrai a persistência de usuários.
type UserRepository interface {
	Create(ctx context.Context, user *User, profile *Profile) error
	FindByID(ctx context.Context, id uuid.UUID) (*User, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	// FindByMicrosoftOID busca pelo vínculo com a conta do Entra ID.
	FindByMicrosoftOID(ctx context.Context, oid string) (*User, error)
	List(ctx context.Context) ([]User, error)
	// UpdateName altera o nome de exibição do usuário.
	UpdateName(ctx context.Context, userID uuid.UUID, name string) error
	// UpdatePassword grava um novo hash de senha. Recebe o hash pronto: a
	// escolha do algoritmo é da camada de infraestrutura, não do domínio.
	UpdatePassword(ctx context.Context, userID uuid.UUID, passwordHash string) error
	// UpdateStatus ativa ou inativa o usuário.
	UpdateStatus(ctx context.Context, userID uuid.UUID, status UserStatus) error
	// UpdateRole altera o papel global do usuário.
	UpdateRole(ctx context.Context, userID uuid.UUID, role Role) error
	// LinkMicrosoftOID grava o vínculo com a conta do Entra ID no primeiro
	// login por SSO. Deve falhar com Conflict se o mesmo oid já pertencer a
	// outro usuário — o banco é a última linha de defesa contra duas contas do
	// Synergy apontando para a mesma pessoa no Entra.
	LinkMicrosoftOID(ctx context.Context, userID uuid.UUID, oid string) error
}

// ProfileRepository abstrai a persistência do perfil/gamificação.
type ProfileRepository interface {
	FindByUserID(ctx context.Context, userID uuid.UUID) (*Profile, error)
	// UpdatePersonalInfo grava hobby, música e banda do perfil; string vazia
	// limpa o campo.
	UpdatePersonalInfo(ctx context.Context, userID uuid.UUID, info PersonalInfo) error
	// ListPersonalMap devolve as pessoas ATIVAS dos times informados, uma linha
	// por vínculo (quem está em dois times aparece duas vezes). Inativos ficam
	// de fora já na consulta.
	ListPersonalMap(ctx context.Context, teamIDs []uuid.UUID) ([]PersonalMapEntry, error)
}

// TeamRepository abstrai a persistência de times.
//
// Create grava o time e o seu Gestor Principal na MESMA transação, garantindo a
// Regra de Negócio 1 (todo time nasce com exatamente 1 Gestor Principal).
type TeamRepository interface {
	Create(ctx context.Context, team *Team, principal *TeamMember) error
	Update(ctx context.Context, team *Team) error
	FindByID(ctx context.Context, id uuid.UUID) (*Team, error)
	List(ctx context.Context) ([]Team, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]Team, error)
}

// TeamMemberRepository abstrai a persistência dos vínculos de membros.
type TeamMemberRepository interface {
	Add(ctx context.Context, member *TeamMember) error
	FindByTeamAndUser(ctx context.Context, teamID, userID uuid.UUID) (*TeamMember, error)
	FindByTeamAndRole(ctx context.Context, teamID uuid.UUID, role TeamRole) (*TeamMember, error)
	ListByTeam(ctx context.Context, teamID uuid.UUID) ([]TeamMemberView, error)
	UpdateRole(ctx context.Context, teamID, userID uuid.UUID, role TeamRole) error
	Remove(ctx context.Context, teamID, userID uuid.UUID) error
	// TransferPrincipal rebaixa o Gestor Principal atual para Colaborador e promove
	// o novo membro a Gestor Principal atomicamente, para que o time nunca fique
	// sem Gestor Principal nem com dois ao mesmo tempo (Regra de Negócio 1).
	TransferPrincipal(ctx context.Context, teamID, fromUserID, toUserID uuid.UUID) error
	// LeadsActiveTeam informa se o usuário é Gestor Principal de algum time ativo.
	// Usado para impedir que a liderança de um time fique com alguém inativo.
	LeadsActiveTeam(ctx context.Context, userID uuid.UUID) (bool, error)
	// ListRolesByUser devolve, por time, o papel que o usuário exerce nele.
	// Serve para a interface saber o que ele pode fazer em cada time sem uma
	// consulta por time.
	ListRolesByUser(ctx context.Context, userID uuid.UUID) (map[uuid.UUID]TeamRole, error)
	// ManagesActiveTeam informa se o usuário exerce QUALQUER papel de gestão
	// (Principal ou Apoio) em algum time ativo. Usado para impedir que ele seja
	// rebaixado a Colaborador global enquanto gere um time.
	ManagesActiveTeam(ctx context.Context, userID uuid.UUID) (bool, error)
}

// BracketRepository abstrai a persistência das chaves do Brackets (PRD seção
// 3.2.2).
type BracketRepository interface {
	// Create grava a chave e os times dela na mesma transação.
	Create(ctx context.Context, session *BracketSession) error
	// FindByID devolve a chave com os times; NotFound se não existir.
	FindByID(ctx context.Context, id uuid.UUID) (*BracketSession, error)
	// FindOpenByCreator devolve a chave aberta mais recente de quem conduz, ou
	// NotFound.
	FindOpenByCreator(ctx context.Context, userID uuid.UUID) (*BracketSession, error)
	// UpdateResult grava escolhas, campeão, vice e conclusão.
	UpdateResult(ctx context.Context, session *BracketSession) error
	// ListByTeams devolve as chaves ligadas a QUALQUER dos times, cada uma uma
	// vez, criadas a partir de `desde` (zero = todas), da mais recente para a
	// mais antiga.
	ListByTeams(ctx context.Context, teamIDs []uuid.UUID, desde time.Time) ([]BracketSession, error)
}
