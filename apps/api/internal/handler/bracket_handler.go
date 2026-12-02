package handler

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/db1group/synergy/apps/api/internal/domain"
	"github.com/db1group/synergy/apps/api/internal/usecase"
)

// BracketHandler expõe o registro das chaves e o painel do Brackets (PRD
// seções 3.2.2 e 3.2.5).
type BracketHandler struct {
	brackets *usecase.BracketUseCase
}

func NewBracketHandler(brackets *usecase.BracketUseCase) *BracketHandler {
	return &BracketHandler{brackets: brackets}
}

// Create — POST /api/v1/brackets
func (h *BracketHandler) Create(w http.ResponseWriter, r *http.Request) {
	actor, err := requireActor(r)
	if err != nil {
		respondError(w, err)
		return
	}

	var req createBracketRequest
	if err := decode(r, &req); err != nil {
		respondError(w, err)
		return
	}

	teamIDs := make([]uuid.UUID, 0, len(req.TeamIDs))
	for _, raw := range req.TeamIDs {
		id, err := parseUUID(raw, "teamIds")
		if err != nil {
			respondError(w, err)
			return
		}
		teamIDs = append(teamIDs, id)
	}

	session, err := h.brackets.Create(r.Context(), actor, usecase.CreateBracketInput{
		Tema:    req.Theme,
		Opcoes:  req.Options,
		TeamIDs: teamIDs,
	})
	if err != nil {
		respondError(w, err)
		return
	}

	respond(w, http.StatusCreated, toBracketResponse(session))
}

// Open — GET /api/v1/brackets/open
//
// 204 quando não há chave aberta: é o caso comum, não um erro.
func (h *BracketHandler) Open(w http.ResponseWriter, r *http.Request) {
	actor, err := requireActor(r)
	if err != nil {
		respondError(w, err)
		return
	}

	session, err := h.brackets.Open(r.Context(), actor)
	if err != nil {
		respondError(w, err)
		return
	}
	if session == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	respond(w, http.StatusOK, toBracketResponse(session))
}

// Get — GET /api/v1/brackets/{bracketId}
func (h *BracketHandler) Get(w http.ResponseWriter, r *http.Request) {
	actor, err := requireActor(r)
	if err != nil {
		respondError(w, err)
		return
	}
	id, err := parseUUID(chi.URLParam(r, "bracketId"), "bracketId")
	if err != nil {
		respondError(w, err)
		return
	}

	session, err := h.brackets.Get(r.Context(), actor, id)
	if err != nil {
		respondError(w, err)
		return
	}

	respond(w, http.StatusOK, toBracketResponse(session))
}

// SaveChoices — PUT /api/v1/brackets/{bracketId}/choices
//
// PUT porque substitui as escolhas por completo, como no Moving Motivators.
func (h *BracketHandler) SaveChoices(w http.ResponseWriter, r *http.Request) {
	actor, err := requireActor(r)
	if err != nil {
		respondError(w, err)
		return
	}
	id, err := parseUUID(chi.URLParam(r, "bracketId"), "bracketId")
	if err != nil {
		respondError(w, err)
		return
	}

	var req saveBracketChoicesRequest
	if err := decode(r, &req); err != nil {
		respondError(w, err)
		return
	}

	session, err := h.brackets.SaveChoices(r.Context(), actor, id, req.Choices, time.Now().UTC())
	if err != nil {
		respondError(w, err)
		return
	}

	respond(w, http.StatusOK, toBracketResponse(session))
}

// TeamDashboard — GET /api/v1/teams/{teamId}/brackets/dashboard?period=30|90|all
func (h *BracketHandler) TeamDashboard(w http.ResponseWriter, r *http.Request) {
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
	h.dashboard(w, r, actor, &teamID)
}

// ConsolidatedDashboard — GET /api/v1/teams/brackets/dashboard?period=30|90|all
//
// Todos os times ativos que a pessoa gere; cada chave conta uma vez, mesmo
// ligada a dois deles.
func (h *BracketHandler) ConsolidatedDashboard(w http.ResponseWriter, r *http.Request) {
	actor, err := requireActor(r)
	if err != nil {
		respondError(w, err)
		return
	}
	h.dashboard(w, r, actor, nil)
}

func (h *BracketHandler) dashboard(w http.ResponseWriter, r *http.Request, actor domain.Actor, teamID *uuid.UUID) {
	periodo := domain.PeriodoDoPainel(r.URL.Query().Get("period"))

	painel, err := h.brackets.Dashboard(r.Context(), actor, teamID, periodo, time.Now().UTC())
	if err != nil {
		respondError(w, err)
		return
	}

	respond(w, http.StatusOK, toBracketDashboardResponse(painel))
}
