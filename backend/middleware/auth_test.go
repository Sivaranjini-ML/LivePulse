package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"livepulse/backend/models"
	"livepulse/backend/services"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestRequireAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	authSvc := services.NewAuthService(nil, "middleware-test-secret", 24)
	// Manually construct a service without DB collection panic since GenerateToken doesn't touch DB.
	user := &models.User{
		ID:       primitive.NewObjectID(),
		Username: "tester",
		Email:    "tester@example.com",
	}
	validToken, err := authSvc.GenerateToken(user)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	router := gin.New()
	router.GET("/protected", RequireAuth(authSvc), func(c *gin.Context) {
		uid, ok := GetUserID(c)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "missing user id"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"user_id": uid.Hex()})
	})

	// Missing Authorization header -> 401.
	req1 := httptest.NewRequest(http.MethodGet, "/protected", nil)
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)
	if w1.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 for missing header, got %d", w1.Code)
	}

	// Invalid Authorization token -> 401.
	req2 := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req2.Header.Set("Authorization", "Bearer invalid.token.value")
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)
	if w2.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 for invalid token, got %d", w2.Code)
	}

	// Valid token -> 200.
	req3 := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req3.Header.Set("Authorization", "Bearer "+validToken)
	w3 := httptest.NewRecorder()
	router.ServeHTTP(w3, req3)
	if w3.Code != http.StatusOK {
		t.Errorf("expected 200 for valid token, got %d", w3.Code)
	}
}

func TestOptionalAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	authSvc := &services.AuthService{}

	router := gin.New()
	router.GET("/public", OptionalAuth(authSvc), func(c *gin.Context) {
		_, ok := GetUserID(c)
		c.JSON(http.StatusOK, gin.H{"authenticated": ok})
	})

	req := httptest.NewRequest(http.MethodGet, "/public", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200 for unauthenticated optional route, got %d", w.Code)
	}
}
