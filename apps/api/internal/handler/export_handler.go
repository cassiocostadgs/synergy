package handler

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/db1group/synergy/apps/api/internal/usecase"
)

// ApiTokenHandler expõe a gestão dos tokens de API da própria pessoa (PRD
// seção 3.5). Só aceita a sessão do navegador: um token não gera outro.
type ApiTokenHandler struct {
	tokens *usecase.ApiTokenUseCase
}

func NewApiTokenHandler(tokens *usecase.ApiTokenUseCase) *ApiTokenHandler {
	return &ApiTokenHandler{tokens: tokens}
}

// List — GET /api/v1/me/api-tokens
func (h *ApiTokenHandler) List(w http.ResponseWriter, r *http.Request) {
	actor, err := requireActor(r)
	if err != nil {
		respondError(w, err)
		return
	}

	tokens, err := h.tokens.List(r.Context(), actor)
	if err != nil {
		respondError(w, err)
		return
	}

	respond(w, http.StatusOK, toApiTokenResponses(tokens, time.Now()))
}

// Create — POST /api/v1/me/api-tokens
//
// A resposta traz o token em texto uma única vez; depois só o prefixo.
func (h *ApiTokenHandler) Create(w http.ResponseWriter, r *http.Request) {
	actor, err := requireActor(r)
	if err != nil {
		respondError(w, err)
		return
	}

	var req createApiTokenRequest
	if err := decode(r, &req); err != nil {
		respondError(w, err)
		return
	}

	agora := time.Now()
	criado, err := h.tokens.Create(r.Context(), actor, usecase.CreateApiTokenInput{
		Nome:         req.Name,
		ValidadeDias: req.ValidityDays,
	}, agora)
	if err != nil {
		respondError(w, err)
		return
	}

	respond(w, http.StatusCreated, createdApiTokenResponse{
		apiTokenResponse: toApiTokenResponse(criado.Token, agora),
		Token:            criado.Segredo,
	})
}

// Revoke — DELETE /api/v1/me/api-tokens/{tokenId}
func (h *ApiTokenHandler) Revoke(w http.ResponseWriter, r *http.Request) {
	actor, err := requireActor(r)
	if err != nil {
		respondError(w, err)
		return
	}
	tokenID, err := parseUUID(chi.URLParam(r, "tokenId"), "tokenId")
	if err != nil {
		respondError(w, err)
		return
	}

	if err := h.tokens.Revoke(r.Context(), actor, tokenID, time.Now()); err != nil {
		respondError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ExportHandler expõe a exportação em JSON para ferramentas externas (PRD
// seção 3.5). Aceita a sessão do navegador ou um token de API.
type ExportHandler struct {
	export *usecase.ExportUseCase
}

func NewExportHandler(export *usecase.ExportUseCase) *ExportHandler {
	return &ExportHandler{export: export}
}

// Teams — GET /api/v1/export/teams
func (h *ExportHandler) Teams(w http.ResponseWriter, r *http.Request) {
	actor, err := requireActor(r)
	if err != nil {
		respondError(w, err)
		return
	}

	times, err := h.export.Teams(r.Context(), actor)
	if err != nil {
		respondError(w, err)
		return
	}

	respond(w, http.StatusOK, toExportTeamsResponse(times, time.Now()))
}

// People — GET /api/v1/export/teams/{teamId}/people
func (h *ExportHandler) People(w http.ResponseWriter, r *http.Request) {
	actor, err := requireActor(r)
	if err != nil {
		respondError(w, err)
		return
	}
	teamID, err := parseUUID(chi.URLParam(r, "teamId"), "teamId")
	if err != nil {
		respondError(w, err)
		return
	}

	agora := time.Now()
	team, pessoas, err := h.export.People(r.Context(), actor, teamID, agora)
	if err != nil {
		respondError(w, err)
		return
	}

	respond(w, http.StatusOK, toExportPeopleResponse(team, pessoas, agora))
}
