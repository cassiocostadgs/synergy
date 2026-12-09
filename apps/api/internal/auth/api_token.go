package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"

	"github.com/db1group/synergy/apps/api/internal/domain"
)

// APITokenGenerator gera e confere tokens de API (PRD seção 3.5).
//
// SHA-256 e não bcrypt: o token tem 256 bits de aleatoriedade, então não há
// dicionário a atacar, e o hash precisa ser consultável por igualdade (é por
// ele que o token é encontrado). bcrypt faz sentido para senha, que é curta e
// escolhida por gente.
type APITokenGenerator struct{}

func NewAPITokenGenerator() APITokenGenerator { return APITokenGenerator{} }

// Generate devolve o token em texto (mostrado uma vez só) e o hash a gravar.
func (APITokenGenerator) Generate() (string, []byte, error) {
	segredo := make([]byte, 32)
	if _, err := rand.Read(segredo); err != nil {
		return "", nil, err
	}
	// O prefixo fixo deixa o token reconhecível por varreduras de segredo
	// (repositório, log, chat) se ele vazar.
	token := domain.PrefixoDoTokenDeAPI + base64.RawURLEncoding.EncodeToString(segredo)
	return token, HashAPIToken(token), nil
}

// Hash calcula o hash de um token recebido, para procurá-lo no banco.
func (APITokenGenerator) Hash(token string) []byte {
	return HashAPIToken(token)
}

func HashAPIToken(token string) []byte {
	soma := sha256.Sum256([]byte(token))
	return soma[:]
}
