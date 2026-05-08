package auth

import (
	"strings"

	"farmgame/internal/httpx"
	"farmgame/internal/middleware"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type loginRequest struct {
	PlayerID int64 `json:"playerId"`
}

func (h *Handler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, 400, "bad_request", "invalid login request")
		return
	}

	result, err := h.service.Login(c.Request.Context(), req.PlayerID)
	if err != nil {
		httpx.Fail(c, 400, "login_failed", err.Error())
		return
	}
	httpx.OK(c, result)
}

func (h *Handler) Logout(c *gin.Context) {
	token := bearerToken(c.GetHeader("Authorization"))
	if err := h.service.Logout(c.Request.Context(), token); err != nil {
		httpx.Fail(c, 500, "logout_failed", err.Error())
		return
	}
	httpx.OK(c, gin.H{"loggedOut": true})
}

func (h *Handler) Session(c *gin.Context) {
	playerID := middleware.CurrentPlayerID(c)
	httpx.OK(c, gin.H{"playerId": playerID})
}

func bearerToken(header string) string {
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}
