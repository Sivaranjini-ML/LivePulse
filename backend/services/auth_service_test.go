package services

import (
	"testing"
	"time"

	"livepulse/backend/models"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestGenerateAndValidateToken(t *testing.T) {
	svc := &AuthService{
		jwtSecret:      []byte("test-secret-key-at-least-32-chars"),
		jwtExpiryHours: 24,
	}

	user := &models.User{
		ID:       primitive.NewObjectID(),
		Username: "alice",
		Email:    "alice@example.com",
	}

	token, err := svc.GenerateToken(user)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	claims, err := svc.ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken failed: %v", err)
	}

	if claims.UserID != user.ID.Hex() {
		t.Errorf("expected UserID %s, got %s", user.ID.Hex(), claims.UserID)
	}
	if claims.Email != user.Email {
		t.Errorf("expected Email %s, got %s", user.Email, claims.Email)
	}
	if claims.Username != user.Username {
		t.Errorf("expected Username %s, got %s", user.Username, claims.Username)
	}
}

func TestValidateTokenRejectsTamperedToken(t *testing.T) {
	svc := &AuthService{
		jwtSecret:      []byte("secret-one"),
		jwtExpiryHours: 24,
	}
	otherSvc := &AuthService{
		jwtSecret:      []byte("secret-two"),
		jwtExpiryHours: 24,
	}

	user := &models.User{
		ID:       primitive.NewObjectID(),
		Username: "bob",
		Email:    "bob@example.com",
	}

	token, err := otherSvc.GenerateToken(user)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	if _, err := svc.ValidateToken(token); err == nil {
		t.Fatal("expected ValidateToken to reject token signed with different secret")
	}
}

func TestBuildPollResultsCalculations(t *testing.T) {
	pollID := primitive.NewObjectID()
	ownerID := primitive.NewObjectID()
	past := time.Now().UTC().Add(-5 * time.Minute)

	poll := &models.Poll{
		ID:        pollID,
		OwnerID:   ownerID,
		OwnerName: "alice",
		Question:  "Favorite backend language?",
		Options: []models.PollOption{
			{ID: "opt-1", Text: "Go", Votes: 1},
			{ID: "opt-2", Text: "Rust", Votes: 0},
		},
		IsClosed:  false,
		ExpiresAt: &past,
	}

	counts := map[string]int64{
		"opt-1": 3,
		"opt-2": 1,
	}

	res := buildPollResults(poll, counts)
	if res.TotalVotes != 4 {
		t.Fatalf("expected TotalVotes=4, got %d", res.TotalVotes)
	}
	if !res.IsClosed {
		t.Fatalf("expected expired poll to report IsClosed=true")
	}
	if res.Options[0].Percentage != 75.0 {
		t.Errorf("expected opt-1 percentage 75.0, got %.1f", res.Options[0].Percentage)
	}
	if res.Options[1].Percentage != 25.0 {
		t.Errorf("expected opt-2 percentage 25.0, got %.1f", res.Options[1].Percentage)
	}
}
