package inventory

import (
	"farmgame/internal/httpx"
	"farmgame/internal/middleware"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) List(c *gin.Context) {
	playerID := middleware.CurrentPlayerID(c)
	items, err := h.repo.List(c.Request.Context(), playerID)
	if err != nil {
		httpx.Fail(c, 500, "inventory_query_failed", err.Error())
		return
	}
	httpx.OK(c, gin.H{"items": items})
}
