package farm

import (
	"farmgame/internal/httpx"
	"farmgame/internal/middleware"
	"farmgame/internal/social"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Me(c *gin.Context) {
	playerID := middleware.CurrentPlayerID(c)
	plots, err := h.service.ListPlots(c.Request.Context(), playerID)
	if err != nil {
		httpx.Fail(c, 500, "farm_query_failed", err.Error())
		return
	}
	httpx.OK(c, gin.H{"plots": plots})
}

func (h *Handler) Visit(c *gin.Context) {
	playerID := middleware.CurrentPlayerID(c)
	targetPlayerID, err := social.ParsePlayerID(c.Param("targetPlayerId"))
	if err != nil {
		httpx.Fail(c, 400, "invalid_target", err.Error())
		return
	}
	plots, err := h.service.Visit(c.Request.Context(), playerID, targetPlayerID)
	if err != nil {
		status, code := StatusCode(err)
		httpx.Fail(c, status, code, err.Error())
		return
	}
	httpx.OK(c, gin.H{"plots": plots})
}

func (h *Handler) Plant(c *gin.Context) {
	playerID := middleware.CurrentPlayerID(c)
	var req PlantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, 400, "bad_request", "invalid plant request")
		return
	}
	resp, err := h.service.Plant(c.Request.Context(), playerID, req)
	if err != nil {
		status, code := StatusCode(err)
		httpx.Fail(c, status, code, err.Error())
		return
	}
	httpx.OK(c, resp)
}

func (h *Handler) Harvest(c *gin.Context) {
	playerID := middleware.CurrentPlayerID(c)
	var req HarvestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, 400, "bad_request", "invalid harvest request")
		return
	}
	resp, err := h.service.Harvest(c.Request.Context(), playerID, req)
	if err != nil {
		status, code := StatusCode(err)
		httpx.Fail(c, status, code, err.Error())
		return
	}
	httpx.OK(c, resp)
}

func (h *Handler) Fertilize(c *gin.Context) {
	playerID := middleware.CurrentPlayerID(c)
	var req FertilizeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, 400, "bad_request", "invalid fertilize request")
		return
	}
	resp, err := h.service.Fertilize(c.Request.Context(), playerID, req)
	if err != nil {
		status, code := StatusCode(err)
		httpx.Fail(c, status, code, err.Error())
		return
	}
	httpx.OK(c, resp)
}

func (h *Handler) Steal(c *gin.Context) {
	playerID := middleware.CurrentPlayerID(c)
	var req StealRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, 400, "bad_request", "invalid steal request")
		return
	}
	resp, err := h.service.Steal(c.Request.Context(), playerID, req)
	if err != nil {
		status, code := StatusCode(err)
		httpx.Fail(c, status, code, err.Error())
		return
	}
	httpx.OK(c, resp)
}
