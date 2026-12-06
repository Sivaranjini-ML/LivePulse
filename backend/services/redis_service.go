package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"livepulse/backend/models"

	"github.com/redis/go-redis/v9"
)

const (
	pollUpdatesChannel = "livepulse:poll_updates"
	pollCacheTTL       = 24 * time.Hour
)

// RedisService manages live vote counters, voter deduplication cache, and Pub/Sub messaging.
type RedisService struct {
	client *redis.Client
}

// NewRedisService creates a new RedisService instance.
func NewRedisService(client *redis.Client) *RedisService {
	return &RedisService{client: client}
}

func pollCountsKey(pollID string) string {
	return fmt.Sprintf("poll:%s:counts", pollID)
}

func pollVotersKey(pollID string) string {
	return fmt.Sprintf("poll:%s:voters", pollID)
}

// InitPollCounts populates Redis with option vote counts from a Poll document.
func (r *RedisService) InitPollCounts(ctx context.Context, poll *models.Poll) error {
	if len(poll.Options) == 0 {
		return nil
	}

	key := pollCountsKey(poll.ID.Hex())
	fields := make(map[string]interface{}, len(poll.Options))
	for _, opt := range poll.Options {
		fields[opt.ID] = opt.Votes
	}

	pipe := r.client.TxPipeline()
	pipe.HSet(ctx, key, fields)
	pipe.Expire(ctx, key, pollCacheTTL)
	_, err := pipe.Exec(ctx)
	return err
}

// GetPollCounts fetches live option counts from Redis.
// Returns (counts, true, nil) on cache hit or (nil, false, nil) on cache miss.
func (r *RedisService) GetPollCounts(ctx context.Context, pollID string) (map[string]int64, bool, error) {
	key := pollCountsKey(pollID)
	raw, err := r.client.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, false, err
	}
	if len(raw) == 0 {
		return nil, false, nil
	}

	counts := make(map[string]int64, len(raw))
	for optID, valStr := range raw {
		val, parseErr := strconv.ParseInt(valStr, 10, 64)
		if parseErr != nil {
			counts[optID] = 0
			continue
		}
		counts[optID] = val
	}
	return counts, true, nil
}

// HasVoted checks the Redis voter set to quickly detect duplicate votes.
func (r *RedisService) HasVoted(ctx context.Context, pollID, voterKey string) (bool, error) {
	return r.client.SIsMember(ctx, pollVotersKey(pollID), voterKey).Result()
}

// MarkVoted records a voterKey in the Redis voter set.
func (r *RedisService) MarkVoted(ctx context.Context, pollID, voterKey string) error {
	key := pollVotersKey(pollID)
	pipe := r.client.TxPipeline()
	pipe.SAdd(ctx, key, voterKey)
	pipe.Expire(ctx, key, pollCacheTTL)
	_, err := pipe.Exec(ctx)
	return err
}

// RecordVoteAndGetCounts atomically increments option vote counters in Redis and records the voter.
// If the Redis hash did not exist yet, it initializes from the fallbackPoll first.
func (r *RedisService) RecordVoteAndGetCounts(
	ctx context.Context,
	poll *models.Poll,
	optionIDs []string,
	voterKey string,
) (map[string]int64, error) {
	pollID := poll.ID.Hex()
	countsKey := pollCountsKey(pollID)
	votersKey := pollVotersKey(pollID)

	exists, err := r.client.Exists(ctx, countsKey).Result()
	if err != nil {
		return nil, err
	}

	if exists == 0 {
		// Poll was already updated in MongoDB; hydrate Redis with authoritative counts + voterKey.
		if err := r.InitPollCounts(ctx, poll); err != nil {
			return nil, err
		}
		if err := r.MarkVoted(ctx, pollID, voterKey); err != nil {
			return nil, err
		}
		counts := make(map[string]int64, len(poll.Options))
		for _, opt := range poll.Options {
			counts[opt.ID] = opt.Votes
		}
		return counts, nil
	}

	pipe := r.client.TxPipeline()
	for _, optID := range optionIDs {
		pipe.HIncrBy(ctx, countsKey, optID, 1)
	}
	pipe.Expire(ctx, countsKey, pollCacheTTL)
	pipe.SAdd(ctx, votersKey, voterKey)
	pipe.Expire(ctx, votersKey, pollCacheTTL)
	hgetAllCmd := pipe.HGetAll(ctx, countsKey)

	if _, err := pipe.Exec(ctx); err != nil {
		return nil, err
	}

	raw := hgetAllCmd.Val()
	counts := make(map[string]int64, len(raw))
	for optID, valStr := range raw {
		val, parseErr := strconv.ParseInt(valStr, 10, 64)
		if parseErr != nil {
			counts[optID] = 0
			continue
		}
		counts[optID] = val
	}
	return counts, nil
}

// DeletePollCache removes Redis keys associated with a deleted poll.
func (r *RedisService) DeletePollCache(ctx context.Context, pollID string) error {
	return r.client.Del(ctx, pollCountsKey(pollID), pollVotersKey(pollID)).Err()
}

// PublishPollUpdate broadcasts updated PollResults to all backend instances via Redis Pub/Sub.
func (r *RedisService) PublishPollUpdate(ctx context.Context, results *models.PollResults) error {
	payload, err := json.Marshal(results)
	if err != nil {
		return fmt.Errorf("marshal poll results: %w", err)
	}
	return r.client.Publish(ctx, pollUpdatesChannel, payload).Err()
}

// SubscribePollUpdates returns a Redis Pub/Sub subscription for live poll updates.
func (r *RedisService) SubscribePollUpdates(ctx context.Context) *redis.PubSub {
	return r.client.Subscribe(ctx, pollUpdatesChannel)
}

// Ping verifies Redis connectivity.
func (r *RedisService) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}
