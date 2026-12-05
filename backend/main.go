package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"livepulse/backend/config"
	"livepulse/backend/handlers"
	"livepulse/backend/routes"
	"livepulse/backend/services"

	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"
)

func main() {
	cfg := config.Load()
	gin.SetMode(cfg.GinMode)

	mongoClient, db, err := config.ConnectMongoDB(cfg)
	if err != nil {
		log.Fatalf("startup: failed to initialize MongoDB: %v", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := mongoClient.Disconnect(ctx); err != nil {
			log.Printf("shutdown: MongoDB disconnect error: %v", err)
		}
	}()
	log.Printf("startup: connected to MongoDB database %q", cfg.MongoDBName)

	redisClient, err := config.ConnectRedis(cfg)
	if err != nil {
		log.Fatalf("startup: failed to initialize Redis: %v", err)
	}
	defer func() {
		if err := redisClient.Close(); err != nil {
			log.Printf("shutdown: Redis close error: %v", err)
		}
	}()
	log.Printf("startup: connected to Redis at %s", cfg.RedisAddr)

	// Initialize services.
	authSvc := services.NewAuthService(db, cfg.JWTSecret, cfg.JWTExpiryHours)
	redisSvc := services.NewRedisService(redisClient)
	pollSvc := services.NewPollService(db, redisSvc)
	wsHub := services.NewWSHub(redisSvc)

	hubCtx, hubCancel := context.WithCancel(context.Background())
	defer hubCancel()
	go wsHub.Run(hubCtx)

	// Initialize HTTP and WebSocket handlers.
	healthHandler := handlers.NewHealthHandler(mongoClient, redisSvc)
	authHandler := handlers.NewAuthHandler(authSvc)
	pollHandler := handlers.NewPollHandler(pollSvc)
	wsHandler := handlers.NewWSHandler(wsHub, pollSvc, cfg.CORSAllowedOrigins)

	// Configure Gin router and routes.
	router := gin.Default()
	router.Use(cors.New(cors.Config{
    AllowOrigins: []string{
        "https://live-pulse-fttg-33pruot5j-live-pulse3.vercel.app",
        "https://live-pulse-fttg-steel.vercel.app",
    },
    AllowMethods: []string{
        "GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS",
    },
    AllowHeaders: []string{
        "Origin", "Content-Type", "Accept", "Authorization",
    },
    AllowCredentials: true,
}))
	if err := router.SetTrustedProxies(nil); err != nil {
		log.Printf("startup: warning setting trusted proxies: %v", err)
	}
	routes.Register(router, cfg, authSvc, healthHandler, authHandler, pollHandler, wsHandler)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("startup: LivePulse backend listening on http://localhost:%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shut down the server.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutdown: stopping LivePulse backend...")
	hubCancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("shutdown: forced server shutdown: %v", err)
	}
	log.Println("shutdown: LivePulse backend stopped cleanly")
}
