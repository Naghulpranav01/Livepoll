package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"livepoll/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type PollHandler struct {
	polls *mongo.Collection
	rdb   *redis.Client
}

func NewPollHandler(db *mongo.Database, rdb *redis.Client) *PollHandler {
	return &PollHandler{
		polls: db.Collection("polls"),
		rdb:   rdb,
	}
}

func shortID(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func countsKey(pollID string) string {
	return fmt.Sprintf("poll:%s:counts", pollID)
}

func votersKey(pollID string) string {
	return fmt.Sprintf("poll:%s:voters", pollID)
}

func channelKey(pollID string) string {
	return fmt.Sprintf("poll:%s:updates", pollID)
}

func (h *PollHandler) CreatePoll(c *gin.Context) {
	var req models.CreatePollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	question := strings.TrimSpace(req.Question)
	if len(question) < 3 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "question must be at least 3 characters"})
		return
	}

	var cleanOpts []models.PollOption
	seen := make(map[string]bool)
	for i, raw := range req.Options {
		text := strings.TrimSpace(raw)
		if text == "" {
			continue
		}
		lower := strings.ToLower(text)
		if seen[lower] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "duplicate poll options are not allowed"})
			return
		}
		seen[lower] = true
		cleanOpts = append(cleanOpts, models.PollOption{
			ID:    fmt.Sprintf("opt_%d_%s", i+1, shortID(2)),
			Text:  text,
			Votes: 0,
		})
	}

	if len(cleanOpts) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "provide at least 2 non-empty options"})
		return
	}

	ownerID := c.MustGet("userID").(primitive.ObjectID)
	poll := models.Poll{
		ID:        shortID(4),
		OwnerID:   ownerID,
		Question:  question,
		Options:   cleanOpts,
		IsClosed:  false,
		CreatedAt: time.Now().UTC(),
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if _, err := h.polls.InsertOne(ctx, poll); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save poll"})
		return
	}

	// Initialize Redis hash for live counts
	fields := make(map[string]interface{}, len(poll.Options))
	for _, opt := range poll.Options {
		fields[opt.ID] = 0
	}
	_ = h.rdb.HSet(ctx, countsKey(poll.ID), fields).Err()

	c.JSON(http.StatusCreated, gin.H{"poll": poll})
}

func (h *PollHandler) ListMyPolls(c *gin.Context) {
	ownerID := c.MustGet("userID").(primitive.ObjectID)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	cursor, err := h.polls.Find(ctx, bson.M{"owner_id": ownerID}, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch polls"})
		return
	}
	defer cursor.Close(ctx)

	var polls []models.Poll
	if err := cursor.All(ctx, &polls); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to decode polls"})
		return
	}

	for i := range polls {
		h.hydrateCounts(ctx, &polls[i])
	}

	if polls == nil {
		polls = []models.Poll{}
	}
	c.JSON(http.StatusOK, gin.H{"polls": polls})
}

func (h *PollHandler) GetPoll(c *gin.Context) {
	pollID := c.Param("id")
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var poll models.Poll
	if err := h.polls.FindOne(ctx, bson.M{"_id": pollID}).Decode(&poll); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "poll not found"})
		return
	}

	h.hydrateCounts(ctx, &poll)
	c.JSON(http.StatusOK, gin.H{"poll": poll})
}

func (h *PollHandler) TogglePoll(c *gin.Context) {
	pollID := c.Param("id")
	ownerID := c.MustGet("userID").(primitive.ObjectID)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var poll models.Poll
	if err := h.polls.FindOne(ctx, bson.M{"_id": pollID, "owner_id": ownerID}).Decode(&poll); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "poll not found"})
		return
	}

	newState := !poll.IsClosed
	_, err := h.polls.UpdateOne(ctx, bson.M{"_id": pollID}, bson.M{"$set": bson.M{"is_closed": newState}})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update poll"})
		return
	}

	poll.IsClosed = newState
	h.hydrateCounts(ctx, &poll)
	h.publishUpdate(ctx, &poll)

	c.JSON(http.StatusOK, gin.H{"poll": poll})
}

func (h *PollHandler) DeletePoll(c *gin.Context) {
	pollID := c.Param("id")
	ownerID := c.MustGet("userID").(primitive.ObjectID)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.polls.DeleteOne(ctx, bson.M{"_id": pollID, "owner_id": ownerID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete poll"})
		return
	}
	if res.DeletedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "poll not found"})
		return
	}

	_ = h.rdb.Del(ctx, countsKey(pollID), votersKey(pollID)).Err()
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func (h *PollHandler) Vote(c *gin.Context) {
	pollID := c.Param("id")
	var req models.VoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "option_id is required"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var poll models.Poll
	if err := h.polls.FindOne(ctx, bson.M{"_id": pollID}).Decode(&poll); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "poll not found"})
		return
	}

	if poll.IsClosed {
		c.JSON(http.StatusForbidden, gin.H{"error": "this poll is closed"})
		return
	}

	validOption := false
	for _, opt := range poll.Options {
		if opt.ID == req.OptionID {
			validOption = true
			break
		}
	}
	if !validOption {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid option_id"})
		return
	}

	voterToken := strings.TrimSpace(req.VoterID)
	if voterToken == "" {
		voterToken = c.ClientIP()
	}

	added, err := h.rdb.SAdd(ctx, votersKey(pollID), voterToken).Result()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "redis error"})
		return
	}
	if added == 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "you have already voted in this poll"})
		return
	}

	if _, err := h.rdb.HIncrBy(ctx, countsKey(pollID), req.OptionID, 1).Result(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to record vote"})
		return
	}

	// Persist vote count to MongoDB
	_, _ = h.polls.UpdateOne(
		ctx,
		bson.M{"_id": pollID, "options.id": req.OptionID},
		bson.M{"$inc": bson.M{"options.$.votes": 1}},
	)

	h.hydrateCounts(ctx, &poll)
	h.publishUpdate(ctx, &poll)

	c.JSON(http.StatusOK, gin.H{"poll": poll})
}

func (h *PollHandler) StreamResults(c *gin.Context) {
	pollID := c.Param("id")

	ctx := c.Request.Context()
	var poll models.Poll
	if err := h.polls.FindOne(ctx, bson.M{"_id": pollID}).Decode(&poll); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "poll not found"})
		return
	}

	h.hydrateCounts(ctx, &poll)

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	pubsub := h.rdb.Subscribe(ctx, channelKey(pollID))
	defer pubsub.Close()

	// Send initial snapshot immediately
	initialBytes, _ := json.Marshal(poll)
	c.SSEvent("update", string(initialBytes))
	c.Writer.Flush()

	ch := pubsub.Channel()
	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()

	c.Stream(func(w io.Writer) bool {
		select {
		case <-ctx.Done():
			return false
		case msg, ok := <-ch:
			if !ok {
				return false
			}
			c.SSEvent("update", msg.Payload)
			return true
		case <-ticker.C:
			c.SSEvent("ping", "keepalive")
			return true
		}
	})
}

func (h *PollHandler) hydrateCounts(ctx context.Context, poll *models.Poll) {
	vals, err := h.rdb.HGetAll(ctx, countsKey(poll.ID)).Result()
	var total int64

	if err == nil && len(vals) > 0 {
		for i := range poll.Options {
			if raw, ok := vals[poll.Options[i].ID]; ok {
				if n, convErr := strconv.ParseInt(raw, 10, 64); convErr == nil {
					poll.Options[i].Votes = n
				}
			}
			total += poll.Options[i].Votes
		}
		poll.Total = total
		return
	}

	// Fallback to MongoDB counts and warm Redis
	fields := make(map[string]interface{}, len(poll.Options))
	for _, opt := range poll.Options {
		fields[opt.ID] = opt.Votes
		total += opt.Votes
	}
	poll.Total = total
	if len(fields) > 0 {
		_ = h.rdb.HSet(ctx, countsKey(poll.ID), fields).Err()
	}
}

func (h *PollHandler) publishUpdate(ctx context.Context, poll *models.Poll) {
	payload, err := json.Marshal(poll)
	if err != nil {
		return
	}
	_ = h.rdb.Publish(ctx, channelKey(poll.ID), string(payload)).Err()
}
