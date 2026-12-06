package services

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"polling/internal/models"
)

var (
	ErrPollClosed   = errors.New("this poll is closed")
	ErrAlreadyVoted = errors.New("you have already voted on this poll")
)

// Tally is what we store in Redis and broadcast to watchers.
type Tally struct {
	Counts []int64 `json:"counts"`
	Total  int64   `json:"total"`
}

type VoteService struct {
	votes *mongo.Collection
	polls *PollService
	rdb   *redis.Client
}

func NewVoteService(db *mongo.Database, polls *PollService, rdb *redis.Client) *VoteService {
	return &VoteService{votes: db.Collection("votes"), polls: polls, rdb: rdb}
}

// EnsureIndexes makes MongoDB itself refuse a second vote from the same voter.
func (s *VoteService) EnsureIndexes(ctx context.Context) error {
	_, err := s.votes.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "pollId", Value: 1}, {Key: "voterKey", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	return err
}

func countsKey(pollID string) string  { return "poll:" + pollID + ":counts" }
func channelName(pollID string) string { return "poll:" + pollID + ":updates" }

// Adds 1 to an option ONLY if the counts key already exists, as one atomic step.
var incrIfExists = redis.NewScript(`
if redis.call('EXISTS', KEYS[1]) == 1 then
  redis.call('HINCRBY', KEYS[1], ARGV[1], 1)
  return 1
end
return 0
`)

func (s *VoteService) Vote(ctx context.Context, pollID string, option int, voterKey string) (*Tally, error) {
	poll, err := s.polls.Get(ctx, pollID)
	if err != nil {
		return nil, err
	}
	if poll.Closed {
		return nil, ErrPollClosed
	}
	if option < 0 || option >= len(poll.Options) {
		return nil, invalid("that option does not exist")
	}

	// 1. MongoDB is the source of truth. The unique index stops double votes.
	_, err = s.votes.InsertOne(ctx, models.Vote{
		PollID:    pollID,
		Option:    option,
		VoterKey:  voterKey,
		CreatedAt: time.Now().UTC(),
	})
	if mongo.IsDuplicateKeyError(err) {
		return nil, ErrAlreadyVoted
	}
	if err != nil {
		return nil, err
	}

	// 2. Update the live counts in Redis.
	n, err := incrIfExists.Run(ctx, s.rdb, []string{countsKey(pollID)}, option).Int()
	var tally *Tally
	if err == nil && n == 1 {
		tally, err = s.Tally(ctx, poll)
	} else {
		// Key missing (or Redis hiccup): rebuild from MongoDB, which already has this vote.
		tally, err = s.rebuild(ctx, poll)
	}
	if err != nil {
		return nil, err
	}

	// 3. Announce the new counts to everyone watching this poll.
	payload, err := json.Marshal(tally)
	if err == nil {
		if perr := s.rdb.Publish(ctx, channelName(pollID), payload).Err(); perr != nil {
			log.Printf("publish failed for poll %s: %v", pollID, perr)
		}
	}
	return tally, nil
}

// Results returns the current counts for a poll.
func (s *VoteService) Results(ctx context.Context, pollID string) (*Tally, error) {
	poll, err := s.polls.Get(ctx, pollID)
	if err != nil {
		return nil, err
	}
	return s.Tally(ctx, poll)
}

// Tally reads counts from Redis, and rebuilds them from MongoDB if Redis has none.
func (s *VoteService) Tally(ctx context.Context, poll *models.Poll) (*Tally, error) {
	vals, err := s.rdb.HGetAll(ctx, countsKey(poll.ID)).Result()
	if err == nil && len(vals) > 0 {
		return tallyFromHash(vals, len(poll.Options)), nil
	}
	return s.rebuild(ctx, poll)
}

// MyVote returns the option this voter chose, or nil if they have not voted.
func (s *VoteService) MyVote(ctx context.Context, pollID, voterKey string) (*int, error) {
	var v models.Vote
	err := s.votes.FindOne(ctx, bson.M{"pollId": pollID, "voterKey": voterKey}).Decode(&v)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &v.Option, nil
}

// rebuild counts the votes in MongoDB and refills Redis.
func (s *VoteService) rebuild(ctx context.Context, poll *models.Poll) (*Tally, error) {
	cur, err := s.votes.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"pollId": poll.ID}}},
		{{Key: "$group", Value: bson.M{"_id": "$option", "n": bson.M{"$sum": 1}}}},
	})
	if err != nil {
		return nil, err
	}
	var rows []struct {
		Option int   `bson:"_id"`
		N      int64 `bson:"n"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return nil, err
	}

	counts := make([]int64, len(poll.Options))
	var total int64
	for _, r := range rows {
		if r.Option >= 0 && r.Option < len(counts) {
			counts[r.Option] = r.N
			total += r.N
		}
	}

	pipe := s.rdb.Pipeline()
	for i, c := range counts {
		pipe.HSet(ctx, countsKey(poll.ID), strconv.Itoa(i), c)
	}
	_, _ = pipe.Exec(ctx) // best effort: MongoDB is the source of truth

	return &Tally{Counts: counts, Total: total}, nil
}

func tallyFromHash(vals map[string]string, n int) *Tally {
	counts := make([]int64, n)
	var total int64
	for i := 0; i < n; i++ {
		c, _ := strconv.ParseInt(vals[strconv.Itoa(i)], 10, 64)
		counts[i] = c
		total += c
	}
	return &Tally{Counts: counts, Total: total}
}

// DeleteForPoll removes a deleted poll's votes and its live counter.
// It is best effort: problems are logged, not returned.
func (s *VoteService) DeleteForPoll(ctx context.Context, pollID string) {
	if _, err := s.votes.DeleteMany(ctx, bson.M{"pollId": pollID}); err != nil {
		log.Printf("cleanup: deleting votes of poll %s failed: %v", pollID, err)
	}
	if err := s.rdb.Del(ctx, countsKey(pollID)).Err(); err != nil {
		log.Printf("cleanup: deleting counter of poll %s failed: %v", pollID, err)
	}
}