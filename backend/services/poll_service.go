package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"livepulse/backend/models"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	ErrValidation    = errors.New("validation failed")
	ErrPollNotFound  = errors.New("poll not found")
	ErrPollClosed    = errors.New("poll is closed")
	ErrPollExpired   = errors.New("poll has expired")
	ErrAlreadyVoted  = errors.New("duplicate vote: you have already voted on this poll")
	ErrUnauthorized  = errors.New("unauthorized action")
	ErrAuthRequired  = errors.New("authentication is required to vote on this poll")
)

// PollService handles poll creation, retrieval, voting, and result calculation.
type PollService struct {
	pollsCol *mongo.Collection
	votesCol *mongo.Collection
	usersCol *mongo.Collection
	redisSvc *RedisService
}

// NewPollService creates a new PollService instance.
func NewPollService(db *mongo.Database, redisSvc *RedisService) *PollService {
	svc := &PollService{
		redisSvc: redisSvc,
	}
	if db != nil {
		svc.pollsCol = db.Collection("polls")
		svc.votesCol = db.Collection("votes")
		svc.usersCol = db.Collection("users")
	}
	return svc
}

// CreatePoll validates and persists a new poll in MongoDB and initializes live counters in Redis.
func (s *PollService) CreatePoll(ctx context.Context, ownerID primitive.ObjectID, ownerName string, req models.CreatePollRequest) (*models.Poll, error) {
	question := strings.TrimSpace(req.Question)
	description := strings.TrimSpace(req.Description)
	if len(question) < 3 {
		return nil, fmt.Errorf("%w: question must be at least 3 characters", ErrValidation)
	}

	seen := make(map[string]bool)
	pollOptions := make([]models.PollOption, 0, len(req.Options))
	for _, rawOpt := range req.Options {
		trimmed := strings.TrimSpace(rawOpt)
		if trimmed == "" {
			return nil, fmt.Errorf("%w: poll options cannot be empty", ErrValidation)
		}
		lower := strings.ToLower(trimmed)
		if seen[lower] {
			return nil, fmt.Errorf("%w: duplicate poll option %q", ErrValidation, trimmed)
		}
		seen[lower] = true
		pollOptions = append(pollOptions, models.PollOption{
			ID:    uuid.NewString(),
			Text:  trimmed,
			Votes: 0,
		})
	}

	if len(pollOptions) < 2 {
		return nil, fmt.Errorf("%w: at least 2 distinct options are required", ErrValidation)
	}

	now := time.Now().UTC()
	var expiresAt *time.Time
	if req.ExpiresInMinutes != nil && *req.ExpiresInMinutes > 0 {
		exp := now.Add(time.Duration(*req.ExpiresInMinutes) * time.Minute)
		expiresAt = &exp
	}

	poll := models.Poll{
		ID:            primitive.NewObjectID(),
		OwnerID:       ownerID,
		OwnerName:     ownerName,
		Question:      question,
		Description:   description,
		Options:       pollOptions,
		AllowMultiple: req.AllowMultiple,
		RequireAuth:   req.RequireAuth,
		IsClosed:      false,
		TotalVotes:    0,
		CreatedAt:     now,
		UpdatedAt:     now,
		ExpiresAt:     expiresAt,
	}

	if _, err := s.pollsCol.InsertOne(ctx, poll); err != nil {
		return nil, fmt.Errorf("insert poll: %w", err)
	}

	if err := s.redisSvc.InitPollCounts(ctx, &poll); err != nil {
		// Non-fatal: cache will re-hydrate on first read/vote.
	}

	return &poll, nil
}

// ListPolls returns paginated polls, optionally filtered by ownerID.
func (s *PollService) ListPolls(ctx context.Context, page, limit int64, ownerID *primitive.ObjectID) (*models.PaginatedPollsResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 50 {
		limit = 12
	}

	filter := bson.M{}
	if ownerID != nil {
		filter["owner_id"] = *ownerID
	}

	total, err := s.pollsCol.CountDocuments(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("count polls: %w", err)
	}

	skip := (page - 1) * limit
	findOpts := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}}).
		SetSkip(skip).
		SetLimit(limit)

	cursor, err := s.pollsCol.Find(ctx, filter, findOpts)
	if err != nil {
		return nil, fmt.Errorf("find polls: %w", err)
	}
	defer cursor.Close(ctx)

	polls := make([]models.Poll, 0)
	if err := cursor.All(ctx, &polls); err != nil {
		return nil, fmt.Errorf("decode polls: %w", err)
	}

	totalPages := int64(math.Ceil(float64(total) / float64(limit)))
	if totalPages == 0 {
		totalPages = 1
	}

	return &models.PaginatedPollsResponse{
		Polls:      polls,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

// GetPollByID loads a poll document from MongoDB.
func (s *PollService) GetPollByID(ctx context.Context, pollIDHex string) (*models.Poll, error) {
	oid, err := primitive.ObjectIDFromHex(pollIDHex)
	if err != nil {
		return nil, ErrPollNotFound
	}

	var poll models.Poll
	if err := s.pollsCol.FindOne(ctx, bson.M{"_id": oid}).Decode(&poll); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrPollNotFound
		}
		return nil, fmt.Errorf("find poll: %w", err)
	}
	return &poll, nil
}

// GetPollResults fetches poll metadata from MongoDB and live vote counts from Redis,
// hydrating Redis on a cache miss.
func (s *PollService) GetPollResults(ctx context.Context, pollIDHex string) (*models.PollResults, error) {
	poll, err := s.GetPollByID(ctx, pollIDHex)
	if err != nil {
		return nil, err
	}

	counts, found, err := s.redisSvc.GetPollCounts(ctx, pollIDHex)
	if err != nil || !found {
		counts = make(map[string]int64, len(poll.Options))
		for _, opt := range poll.Options {
			counts[opt.ID] = opt.Votes
		}
		_ = s.redisSvc.InitPollCounts(ctx, poll)
	}

	return buildPollResults(poll, counts), nil
}

// CastVote validates and records a vote in MongoDB, updates Redis live counters,
// and publishes real-time results via Redis Pub/Sub.
func (s *PollService) CastVote(
	ctx context.Context,
	pollIDHex string,
	userID *primitive.ObjectID,
	voterKey string,
	ipAddress string,
	optionIDs []string,
) (*models.PollResults, error) {
	poll, err := s.GetPollByID(ctx, pollIDHex)
	if err != nil {
		return nil, err
	}

	if poll.RequireAuth && userID == nil {
		return nil, ErrAuthRequired
	}
	if poll.IsClosed {
		return nil, ErrPollClosed
	}
	if poll.ExpiresAt != nil && time.Now().UTC().After(*poll.ExpiresAt) {
		return nil, ErrPollExpired
	}

	if len(optionIDs) == 0 {
		return nil, fmt.Errorf("%w: at least one option_id must be selected", ErrValidation)
	}
	if !poll.AllowMultiple && len(optionIDs) > 1 {
		return nil, fmt.Errorf("%w: this poll allows only one option", ErrValidation)
	}

	// Validate option IDs belong to this poll and deduplicate selected options.
	validOpts := make(map[string]bool, len(poll.Options))
	for _, opt := range poll.Options {
		validOpts[opt.ID] = true
	}

	deduped := make([]string, 0, len(optionIDs))
	seenOpt := make(map[string]bool, len(optionIDs))
	for _, rawID := range optionIDs {
		optID := strings.TrimSpace(rawID)
		if !validOpts[optID] {
			return nil, fmt.Errorf("%w: invalid option id %q", ErrValidation, optID)
		}
		if !seenOpt[optID] {
			seenOpt[optID] = true
			deduped = append(deduped, optID)
		}
	}

	// Fast duplicate vote check in Redis.
	if voted, redisErr := s.redisSvc.HasVoted(ctx, pollIDHex, voterKey); redisErr == nil && voted {
		return nil, ErrAlreadyVoted
	}

	// Persistent duplicate check + write in MongoDB via unique compound index (poll_id, voter_key).
	now := time.Now().UTC()
	vote := models.Vote{
		ID:        primitive.NewObjectID(),
		PollID:    poll.ID,
		UserID:    userID,
		VoterKey:  voterKey,
		OptionIDs: deduped,
		IPAddress: ipAddress,
		CreatedAt: now,
	}

	if _, err := s.votesCol.InsertOne(ctx, vote); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			_ = s.redisSvc.MarkVoted(ctx, pollIDHex, voterKey)
			return nil, ErrAlreadyVoted
		}
		return nil, fmt.Errorf("insert vote: %w", err)
	}

	// Atomically increment option vote counts and total_votes in MongoDB.
	update := bson.M{
		"$inc": bson.M{
			"options.$[elem].votes": 1,
			"total_votes":           int64(len(deduped)),
		},
		"$set": bson.M{
			"updated_at": now,
		},
	}
	updateOpts := options.FindOneAndUpdate().
		SetArrayFilters(options.ArrayFilters{
			Filters: []interface{}{bson.M{"elem.id": bson.M{"$in": deduped}}},
		}).
		SetReturnDocument(options.After)

	var updatedPoll models.Poll
	if err := s.pollsCol.FindOneAndUpdate(ctx, bson.M{"_id": poll.ID}, update, updateOpts).Decode(&updatedPoll); err != nil {
		return nil, fmt.Errorf("increment poll votes: %w", err)
	}

	// Update Redis live counters and fetch live totals.
	counts, err := s.redisSvc.RecordVoteAndGetCounts(ctx, &updatedPoll, deduped, voterKey)
	if err != nil {
		// Fall back to authoritative MongoDB counts if Redis fails temporarily.
		counts = make(map[string]int64, len(updatedPoll.Options))
		for _, opt := range updatedPoll.Options {
			counts[opt.ID] = opt.Votes
		}
	}

	results := buildPollResults(&updatedPoll, counts)

	// Broadcast live results to all connected WebSocket clients via Redis Pub/Sub.
	if err := s.redisSvc.PublishPollUpdate(ctx, results); err != nil {
		// Non-fatal: vote was persisted.
	}

	return results, nil
}

// HasUserVoted checks whether the given voterKey has already voted on the poll.
func (s *PollService) HasUserVoted(ctx context.Context, pollIDHex, voterKey string) (bool, error) {
	if voted, err := s.redisSvc.HasVoted(ctx, pollIDHex, voterKey); err == nil && voted {
		return true, nil
	}

	oid, err := primitive.ObjectIDFromHex(pollIDHex)
	if err != nil {
		return false, ErrPollNotFound
	}

	count, err := s.votesCol.CountDocuments(ctx, bson.M{
		"poll_id":   oid,
		"voter_key": voterKey,
	})
	if err != nil {
		return false, err
	}
	if count > 0 {
		_ = s.redisSvc.MarkVoted(ctx, pollIDHex, voterKey)
		return true, nil
	}
	return false, nil
}

// ClosePoll marks a poll as closed (only allowed for the poll owner) and publishes an update.
func (s *PollService) ClosePoll(ctx context.Context, pollIDHex string, ownerID primitive.ObjectID) (*models.PollResults, error) {
	poll, err := s.GetPollByID(ctx, pollIDHex)
	if err != nil {
		return nil, err
	}
	if poll.OwnerID != ownerID {
		return nil, ErrUnauthorized
	}

	now := time.Now().UTC()
	updateOpts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var updated models.Poll
	err = s.pollsCol.FindOneAndUpdate(
		ctx,
		bson.M{"_id": poll.ID},
		bson.M{"$set": bson.M{"is_closed": true, "updated_at": now}},
		updateOpts,
	).Decode(&updated)
	if err != nil {
		return nil, fmt.Errorf("close poll: %w", err)
	}

	results, err := s.GetPollResults(ctx, pollIDHex)
	if err != nil {
		return nil, err
	}
	results.IsClosed = true
	results.UpdatedAt = now
	_ = s.redisSvc.PublishPollUpdate(ctx, results)

	return results, nil
}

// DeletePoll removes a poll and all its vote records (only allowed for the poll owner).
func (s *PollService) DeletePoll(ctx context.Context, pollIDHex string, ownerID primitive.ObjectID) error {
	poll, err := s.GetPollByID(ctx, pollIDHex)
	if err != nil {
		return err
	}
	if poll.OwnerID != ownerID {
		return ErrUnauthorized
	}

	if _, err := s.pollsCol.DeleteOne(ctx, bson.M{"_id": poll.ID}); err != nil {
		return fmt.Errorf("delete poll: %w", err)
	}
	if _, err := s.votesCol.DeleteMany(ctx, bson.M{"poll_id": poll.ID}); err != nil {
		return fmt.Errorf("delete poll votes: %w", err)
	}
	_ = s.redisSvc.DeletePollCache(ctx, pollIDHex)
	return nil
}

func buildPollResults(poll *models.Poll, counts map[string]int64) *models.PollResults {
	var totalVotes int64
	for _, opt := range poll.Options {
		if c, ok := counts[opt.ID]; ok {
			totalVotes += c
		} else {
			totalVotes += opt.Votes
		}
	}

	optionResults := make([]models.PollOptionResult, len(poll.Options))
	for i, opt := range poll.Options {
		votes := opt.Votes
		if c, ok := counts[opt.ID]; ok {
			votes = c
		}
		var pct float64
		if totalVotes > 0 {
			pct = math.Round((float64(votes)/float64(totalVotes))*1000) / 10
		}
		optionResults[i] = models.PollOptionResult{
			ID:         opt.ID,
			Text:       opt.Text,
			Votes:      votes,
			Percentage: pct,
		}
	}

	isClosed := poll.IsClosed
	if poll.ExpiresAt != nil && time.Now().UTC().After(*poll.ExpiresAt) {
		isClosed = true
	}

	return &models.PollResults{
		PollID:        poll.ID.Hex(),
		OwnerID:       poll.OwnerID.Hex(),
		OwnerName:     poll.OwnerName,
		Question:      poll.Question,
		Description:   poll.Description,
		AllowMultiple: poll.AllowMultiple,
		RequireAuth:   poll.RequireAuth,
		IsClosed:      isClosed,
		TotalVotes:    totalVotes,
		Options:       optionResults,
		CreatedAt:     poll.CreatedAt,
		ExpiresAt:     poll.ExpiresAt,
		UpdatedAt:     time.Now().UTC(),
	}
}
