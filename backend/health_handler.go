package handlers

import (
	"context"
	"net/http"
	"time"

	"livepulse/backend/services"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

// HealthHandler exposes server, MongoDB, and Redis health checks.
type HealthHandler struct {
	mongoClient *mongo.Client
	redisSvc    *services.RedisService
}

// NewHealthHandler creates a new HealthHandler.
func NewHealthHandler(mongoClient *mongo.Client, redisSvc *services.RedisService) *HealthHandler {
	return &HealthHandler{
		mongoClient: mongoClient,
		redisSvc:    redisSvc,
	}
}

// Check verifies connectivity to MongoDB and Redis.
func (h *HealthHandler) Check(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	mongoStatus := "up"
	if err := h.mongoClient.Ping(ctx, nil); err != nil {
		mongoStatus = "down"
	}

	redisStatus := "up"
	if err := h.redisSvc.Ping(ctx); err != nil {
		redisStatus = "down"
	}

	statusCode := http.StatusOK
	overall := "ok"
	if mongoStatus != "up" || redisStatus != "up" {
		statusCode = http.StatusServiceUnavailable
		overall = "degraded"
	}

	c.JSON(statusCode, gin.H{
		"status":  overall,
		"service": "livepulse-backend",
		"mongodb": mongoStatus,
		"redis":   redisStatus,
		"time":    time.Now().UTC(),
	})
}
