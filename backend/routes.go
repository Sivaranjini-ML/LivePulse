package routes

import (
	"livepulse/backend/config"
	"livepulse/backend/handlers"
	"livepulse/backend/middleware"
	"livepulse/backend/services"

	"github.com/gin-gonic/gin"
)

// Register configures all HTTP and WebSocket routes on the Gin engine.
func Register(
	router *gin.Engine,
	cfg *config.Config,
	authSvc *services.AuthService,
	healthHandler *handlers.HealthHandler,
	authHandler *handlers.AuthHandler,
	pollHandler *handlers.PollHandler,
	wsHandler *handlers.WSHandler,
) {
	router.Use(middleware.CORSMiddleware(cfg.CORSAllowedOrigins))

	api := router.Group("/api")
	{
		api.GET("/health", healthHandler.Check)

		// Authentication routes
		authGroup := api.Group("/auth")
		{
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
			authGroup.GET("/me", middleware.RequireAuth(authSvc), authHandler.Me)
		}

		// Poll routes
		pollsGroup := api.Group("/polls")
		{
			pollsGroup.GET("", pollHandler.ListPolls)
			pollsGroup.GET("/mine", middleware.RequireAuth(authSvc), pollHandler.ListMyPolls)
			pollsGroup.POST("", middleware.RequireAuth(authSvc), pollHandler.CreatePoll)
			pollsGroup.GET("/:id", middleware.OptionalAuth(authSvc), pollHandler.GetPoll)
			pollsGroup.GET("/:id/results", pollHandler.GetResults)
			pollsGroup.POST("/:id/vote", middleware.OptionalAuth(authSvc), pollHandler.Vote)
			pollsGroup.PATCH("/:id/close", middleware.RequireAuth(authSvc), pollHandler.ClosePoll)
			pollsGroup.DELETE("/:id", middleware.RequireAuth(authSvc), pollHandler.DeletePoll)
		}

		// Real-time WebSocket endpoint
		api.GET("/ws/polls/:id", wsHandler.ServePollWS)
	}
}
