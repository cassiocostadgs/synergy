package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/db1group/synergy/apps/api/internal/usecase"
)

// PersonalMapHandler expõe o Personal Map — "Conheça o Time" (PRD seção 3.2.6).
type PersonalMapHandler struct {
	personalMap *usecase.PersonalMapUseCase
}

func NewPersonalMapHandler(personalMap *usecase.PersonalMapUseCase) *PersonalMapHandler {
	return &PersonalMapHandler{personalMap: personalMap}
}

// ForTeam — GET /api/v1/teams/{teamId}/personal-map
func (h *PersonalMapHandler) ForTeam(w http.ResponseWriter, r *http.Request) {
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

	mapa, err := h.personalMap.ForTeam(r.Context(), actor, teamID)
	if err != nil {
		respondError(w, err)
		return
	}

	respond(w, http.StatusOK, toPersonalMapResponse(mapa))
}

// ForAllMyTeams — GET /api/v1/teams/personal-map
//
// Consolidado dos times ativos da pessoa (todos os ativos, para o Admin). Cada
// pessoa aparece uma vez, com a lista dos times em que está.
func (h *PersonalMapHandler) ForAllMyTeams(w http.ResponseWriter, r *http.Request) {
	actor, err := requireActor(r)
	if err != nil {
		respondError(w, err)
		return
	}

	mapa, err := h.personalMap.ForAllMyTeams(r.Context(), actor)
	if err != nil {
		respondError(w, err)
		return
	}

	respond(w, http.StatusOK, toPersonalMapResponse(mapa))
}
