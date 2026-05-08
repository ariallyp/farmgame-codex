package server

import (
	"time"

	"farmgame/internal/auth"
	"farmgame/internal/config"
	"farmgame/internal/farm"
	"farmgame/internal/httpx"
	"farmgame/internal/inventory"
	"farmgame/internal/middleware"
	"farmgame/internal/session"
	"farmgame/internal/social"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	goredis "github.com/redis/go-redis/v9"
)

func NewRouter(cfg *config.Config, db *sqlx.DB, redis *goredis.Client) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	sessionStore := session.NewStore(redis, time.Duration(cfg.App.SessionTTLSeconds)*time.Second)
	gameConfig, err := config.LoadGameConfig("configs/crops.yaml", "configs/farm_levels.yaml", "configs/fertilizers.yaml")
	if err != nil {
		panic(err)
	}
	authService := auth.NewService(db, cfg.App, sessionStore)
	authHandler := auth.NewHandler(authService)
	farmService := farm.NewService(db, gameConfig)
	farmHandler := farm.NewHandler(farmService)
	inventoryHandler := inventory.NewHandler(inventory.NewRepository(db))
	socialService := social.NewService(db, redis)
	socialHandler := social.NewHandler(socialService)

	router.GET("/healthz", func(c *gin.Context) {
		httpx.OK(c, gin.H{"status": "ok"})
	})

	api := router.Group("/api")
	api.POST("/auth/login", authHandler.Login)
	api.POST("/auth/logout", authHandler.Logout)

	protected := api.Group("")
	protected.Use(middleware.Auth(sessionStore))
	protected.GET("/auth/session", authHandler.Session)
	protected.GET("/farm/me", farmHandler.Me)
	protected.GET("/farm/visit/:targetPlayerId", farmHandler.Visit)
	protected.POST("/farm/plant", farmHandler.Plant)
	protected.POST("/farm/fertilize", farmHandler.Fertilize)
	protected.POST("/farm/harvest", farmHandler.Harvest)
	protected.POST("/farm/steal", farmHandler.Steal)
	protected.GET("/inventory", inventoryHandler.List)
	protected.POST("/friends/requests", socialHandler.Request)
	protected.GET("/friends/requests", socialHandler.ListRequests)
	protected.POST("/friends/requests/:requestId/accept", socialHandler.Accept)
	protected.POST("/friends/requests/:requestId/reject", socialHandler.Reject)
	protected.GET("/friends", socialHandler.List)
	protected.DELETE("/friends/:friendPlayerId", socialHandler.Delete)

	return router
}
