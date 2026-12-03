package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// PollOption represents a selectable choice in a poll.
type PollOption struct {
	ID    string `bson:"id" json:"id"`
	Text  string `bson:"text" json:"text"`
	Votes int64  `bson:"votes" json:"votes"`
}

// Poll represents a poll document stored in MongoDB.
type Poll struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	OwnerID       primitive.ObjectID `bson:"owner_id" json:"owner_id"`
	OwnerName     string             `bson:"owner_name" json:"owner_name"`
	Question      string             `bson:"question" json:"question"`
	Description   string             `bson:"description,omitempty" json:"description,omitempty"`
	Options       []PollOption       `bson:"options" json:"options"`
	AllowMultiple bool               `bson:"allow_multiple" json:"allow_multiple"`
	RequireAuth   bool               `bson:"require_auth" json:"require_auth"`
	IsClosed      bool               `bson:"is_closed" json:"is_closed"`
	TotalVotes    int64              `bson:"total_votes" json:"total_votes"`
	CreatedAt     time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt     time.Time          `bson:"updated_at" json:"updated_at"`
	ExpiresAt     *time.Time         `bson:"expires_at,omitempty" json:"expires_at,omitempty"`
}

// CreatePollRequest validates incoming poll creation payloads.
type CreatePollRequest struct {
	Question         string   `json:"question" binding:"required,min=3,max=300"`
	Description      string   `json:"description" binding:"max=1000"`
	Options          []string `json:"options" binding:"required,min=2,max=20,dive,required,min=1,max=150"`
	AllowMultiple    bool     `json:"allow_multiple"`
	RequireAuth      bool     `json:"require_auth"`
	ExpiresInMinutes *int64   `json:"expires_in_minutes" binding:"omitempty,min=1,max=43200"`
}

// PollOptionResult represents live counts and percentage for an option.
type PollOptionResult struct {
	ID         string  `json:"id"`
	Text       string  `json:"text"`
	Votes      int64   `json:"votes"`
	Percentage float64 `json:"percentage"`
}

// PollResults is the real-time result payload served by REST and WebSocket broadcasts.
type PollResults struct {
	PollID        string             `json:"poll_id"`
	OwnerID       string             `json:"owner_id"`
	OwnerName     string             `json:"owner_name"`
	Question      string             `json:"question"`
	Description   string             `json:"description,omitempty"`
	AllowMultiple bool               `json:"allow_multiple"`
	RequireAuth   bool               `json:"require_auth"`
	IsClosed      bool               `json:"is_closed"`
	TotalVotes    int64              `json:"total_votes"`
	Options       []PollOptionResult `json:"options"`
	CreatedAt     time.Time          `json:"created_at"`
	ExpiresAt     *time.Time         `json:"expires_at,omitempty"`
	UpdatedAt     time.Time          `json:"updated_at"`
}

// PaginatedPollsResponse wraps paginated poll lists.
type PaginatedPollsResponse struct {
	Polls      []Poll `json:"polls"`
	Total      int64  `json:"total"`
	Page       int64  `json:"page"`
	Limit      int64  `json:"limit"`
	TotalPages int64  `json:"total_pages"`
}
