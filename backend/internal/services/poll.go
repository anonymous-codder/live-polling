package services

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"polling/internal/ids"
	"polling/internal/models"
)

var (
	ErrPollNotFound = errors.New("poll not found")
	ErrForbidden    = errors.New("you do not own this poll")
)

// ValidationError carries a message that is safe to show to the user.
type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }

func invalid(msg string) error { return &ValidationError{Msg: msg} }

type PollService struct {
	polls *mongo.Collection

	// OnDeleted runs after a poll is deleted, so related data can be cleaned up.
	OnDeleted func(ctx context.Context, pollID string)
}

func NewPollService(db *mongo.Database) *PollService {
	return &PollService{polls: db.Collection("polls")}
}

// EnsureIndexes speeds up "my polls" (filter by owner, newest first).
func (s *PollService) EnsureIndexes(ctx context.Context) error {
	_, err := s.polls.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "ownerId", Value: 1}, {Key: "createdAt", Value: -1}},
	})
	return err
}

// cleanPoll trims and checks the user's input. It touches no database, so it is easy to test.
func cleanPoll(question string, opts []string) (string, []string, error) {
	question = strings.TrimSpace(question)
	if n := utf8.RuneCountInString(question); n < 3 || n > 200 {
		return "", nil, invalid("question must be 3 to 200 characters")
	}

	clean := make([]string, 0, len(opts))
	seen := make(map[string]bool)
	for _, o := range opts {
		o = strings.TrimSpace(o)
		if o == "" || utf8.RuneCountInString(o) > 100 {
			return "", nil, invalid("each option must be 1 to 100 characters")
		}
		key := strings.ToLower(o)
		if seen[key] {
			return "", nil, invalid("options must be different from each other")
		}
		seen[key] = true
		clean = append(clean, o)
	}
	if len(clean) < 2 || len(clean) > 10 {
		return "", nil, invalid("a poll needs 2 to 10 options")
	}
	return question, clean, nil
}

func (s *PollService) Create(ctx context.Context, ownerID, question string, opts []string) (*models.Poll, error) {
	question, clean, err := cleanPoll(question, opts)
	if err != nil {
		return nil, err
	}

	poll := &models.Poll{
		Question:  question,
		Options:   clean,
		OwnerID:   ownerID,
		CreatedAt: time.Now().UTC(),
	}

	// Short IDs could (very rarely) collide, so retry a few times.
	for attempt := 0; attempt < 3; attempt++ {
		poll.ID = ids.New(4)
		_, err := s.polls.InsertOne(ctx, poll)
		if err == nil {
			return poll, nil
		}
		if !mongo.IsDuplicateKeyError(err) {
			return nil, err
		}
	}
	return nil, errors.New("could not generate a unique poll id")
}

func (s *PollService) Get(ctx context.Context, id string) (*models.Poll, error) {
	var poll models.Poll
	err := s.polls.FindOne(ctx, bson.M{"_id": id}).Decode(&poll)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrPollNotFound
	}
	if err != nil {
		return nil, err
	}
	return &poll, nil
}

func (s *PollService) ListByOwner(ctx context.Context, ownerID string) ([]models.Poll, error) {
	cur, err := s.polls.Find(ctx, bson.M{"ownerId": ownerID},
		options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}).SetLimit(100))
	if err != nil {
		return nil, err
	}
	var out []models.Poll
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = []models.Poll{}
	}
	return out, nil
}

// Close only matches if BOTH the id and the owner match.
func (s *PollService) Close(ctx context.Context, id, ownerID string) error {
	res, err := s.polls.UpdateOne(ctx,
		bson.M{"_id": id, "ownerId": ownerID},
		bson.M{"$set": bson.M{"closed": true}})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return s.missingOrForbidden(ctx, id)
	}
	return nil
}

func (s *PollService) Delete(ctx context.Context, id, ownerID string) error {
	res, err := s.polls.DeleteOne(ctx, bson.M{"_id": id, "ownerId": ownerID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return s.missingOrForbidden(ctx, id)
	}
	if s.OnDeleted != nil {
		s.OnDeleted(ctx, id) // remove the poll's votes and live counter
	}
	return nil
}

// Nothing matched: either the poll does not exist, or it belongs to someone else.
func (s *PollService) missingOrForbidden(ctx context.Context, id string) error {
	if _, err := s.Get(ctx, id); err != nil {
		return err // ErrPollNotFound or a database error
	}
	return ErrForbidden
}