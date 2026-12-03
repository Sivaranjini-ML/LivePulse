package handlers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"livepulse/backend/middleware"
	"livepulse/backend/models"
	"livepulse/backend/services"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestAuthAndPollInputValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	authSvc := services.NewAuthService(nil, "validation-test-secret", 24)
	authHandler := NewAuthHandler(authSvc)
	pollHandler := NewPollHandler(services.NewPollService(nil, nil))

	user := &models.User{
		ID:       primitive.NewObjectID(),
		Username: "alice",
		Email:    "alice@example.com",
	}
	token, err := authSvc.GenerateToken(user)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	router := gin.New()
	router.POST("/api/auth/register", authHandler.Register)
	router.POST("/api/auth/login", authHandler.Login)
	router.POST("/api/polls", middleware.RequireAuth(authSvc), pollHandler.CreatePoll)
	router.POST("/api/polls/:id/vote", middleware.OptionalAuth(authSvc), pollHandler.Vote)

	// Invalid email on register -> 400
	req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBufferString(`{"username":"ab","email":"not-an-email","password":"password123"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid email on register, got %d", w.Code)
	}

	// Short password on register -> 400
	req2 := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBufferString(`{"username":"alice","email":"alice@example.com","password":"123"}`))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)
	if w2.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for short password on register, got %d", w2.Code)
	}

	// Poll with fewer than 2 options -> 400
	req3 := httptest.NewRequest(http.MethodPost, "/api/polls", bytes.NewBufferString(`{"question":"Only one option?","options":["Yes"]}`))
	req3.Header.Set("Content-Type", "application/json")
	req3.Header.Set("Authorization", "Bearer "+token)
	w3 := httptest.NewRecorder()
	router.ServeHTTP(w3, req3)
	if w3.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for <2 options on CreatePoll, got %d", w3.Code)
	}

	// Vote with empty option_ids and no option_id -> 400
	req4 := httptest.NewRequest(http.MethodPost, "/api/polls/64b000000000000000000001/vote", bytes.NewBufferString(`{}`))
	req4.Header.Set("Content-Type", "application/json")
	w4 := httptest.NewRecorder()
	router.ServeHTTP(w4, req4)
	if w4.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for empty vote payload, got %d", w4.Code)
	}
}
