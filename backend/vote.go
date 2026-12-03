package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Vote represents an individual vote record persisted in MongoDB.
type Vote struct {
	ID        primitive.ObjectID  `bson:"_id,omitempty" json:"id"`
	PollID    primitive.ObjectID  `bson:"poll_id" json:"poll_id"`
	UserID    *primitive.ObjectID `bson:"user_id,omitempty" json:"user_id,omitempty"`
	VoterKey  string              `bson:"voter_key" json:"-"`
	OptionIDs []string            `bson:"option_ids" json:"option_ids"`
	IPAddress string              `bson:"ip_address,omitempty" json:"-"`
	CreatedAt time.Time           `bson:"created_at" json:"created_at"`
}

// CastVoteRequest validates an incoming vote payload.
// Accepts either option_ids (array) or option_id (single option convenience).
type CastVoteRequest struct {
	OptionIDs []string `json:"option_ids" binding:"omitempty,min=1,max=20,dive,required"`
	OptionID  string   `json:"option_id" binding:"omitempty"`
	VoterID   string   `json:"voter_id" binding:"omitempty,max=128"`
}
