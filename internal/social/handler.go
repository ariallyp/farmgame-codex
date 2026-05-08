package social

import (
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

type requestBody struct {
	TargetPlayerID int64 `json:"targetPlayerId"`
}

func (h *Handler) Request(c *gin.Context) {
	playerID := middleware.CurrentPlayerID(c)
	var req requestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, 400, "bad_request", "invalid friend request")
		return
	}
	if err := h.service.Request(c.Request.Context(), playerID, req.TargetPlayerID); err != nil {
		status, code := StatusCode(err)
		httpx.Fail(c, status, code, err.Error())
		return
	}
	httpx.OK(c, gin.H{"requested": true})
}

func (h *Handler) ListRequests(c *gin.Context) {
	playerID := middleware.CurrentPlayerID(c)
	requests, err := h.service.ListPendingRequests(c.Request.Context(), playerID)
	if err != nil {
		httpx.Fail(c, 500, "friend_requests_query_failed", err.Error())
		return
	}
	httpx.OK(c, gin.H{"requests": requests})
}

func (h *Handler) Accept(c *gin.Context) {
	playerID := middleware.CurrentPlayerID(c)
	requesterID, err := ParsePlayerID(c.Param("requestId"))
	if err != nil {
		httpx.Fail(c, 400, "invalid_request_id", err.Error())
		return
	}
	if err := h.service.Accept(c.Request.Context(), playerID, requesterID); err != nil {
		status, code := StatusCode(err)
		httpx.Fail(c, status, code, err.Error())
		return
	}
	httpx.OK(c, gin.H{"accepted": true, "friendPlayerId": requesterID})
}

func (h *Handler) Reject(c *gin.Context) {
	playerID := middleware.CurrentPlayerID(c)
	requesterID, err := ParsePlayerID(c.Param("requestId"))
	if err != nil {
		httpx.Fail(c, 400, "invalid_request_id", err.Error())
		return
	}
	if err := h.service.Reject(c.Request.Context(), playerID, requesterID); err != nil {
		status, code := StatusCode(err)
		httpx.Fail(c, status, code, err.Error())
		return
	}
	httpx.OK(c, gin.H{"rejected": true})
}

func (h *Handler) List(c *gin.Context) {
	playerID := middleware.CurrentPlayerID(c)
	friends, err := h.service.ListFriends(c.Request.Context(), playerID)
	if err != nil {
		httpx.Fail(c, 500, "friends_query_failed", err.Error())
		return
	}
	httpx.OK(c, gin.H{"friends": friends})
}

func (h *Handler) Delete(c *gin.Context) {
	playerID := middleware.CurrentPlayerID(c)
	friendID, err := ParsePlayerID(c.Param("friendPlayerId"))
	if err != nil {
		httpx.Fail(c, 400, "invalid_friend_id", err.Error())
		return
	}
	if err := h.service.Delete(c.Request.Context(), playerID, friendID); err != nil {
		status, code := StatusCode(err)
		httpx.Fail(c, status, code, err.Error())
		return
	}
	httpx.OK(c, gin.H{"deleted": true})
}
