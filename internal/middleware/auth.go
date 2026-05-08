package middleware

import (
	"strings"

	"farmgame/internal/httpx"
	"farmgame/internal/session"

	"github.com/gin-gonic/gin"
)

const playerIDKey = "playerID"

func Auth(store *session.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := bearerToken(c.GetHeader("Authorization"))
		if token == "" {
			httpx.Fail(c, 401, "unauthorized", "missing token")
			c.Abort()
			return
		}

		playerID, err := store.Get(c.Request.Context(), token)
		if err != nil {
			httpx.Fail(c, 401, "unauthorized", "invalid token")
			c.Abort()
			return
		}
		c.Set(playerIDKey, playerID)
		c.Next()
	}
}

func CurrentPlayerID(c *gin.Context) int64 {
	value, exists := c.Get(playerIDKey)
	if !exists {
		return 0
	}
	playerID, _ := value.(int64)
	return playerID
}

func bearerToken(header string) string {
	if header == "" {
		return ""
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}
