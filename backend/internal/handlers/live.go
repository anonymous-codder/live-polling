package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"polling/internal/realtime"
	"polling/internal/services"
)

type LiveHandler struct {
	polls *services.PollService
	votes *services.VoteService
	hub   *realtime.Hub
}

func NewLiveHandler(polls *services.PollService, votes *services.VoteService, hub *realtime.Hub) *LiveHandler {
	return &LiveHandler{polls: polls, votes: votes, hub: hub}
}

// Stream keeps the connection open and writes the counts whenever they change.
func (h *LiveHandler) Stream(c *gin.Context) {
	ctx := c.Request.Context()

	poll, err := h.polls.Get(ctx, c.Param("id"))
	if errors.Is(err, services.ErrPollNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "poll not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "something went wrong"})
		return
	}

	// Subscribe FIRST, then read the counts, so no update can slip through the gap.
	updates, unsubscribe := h.hub.Subscribe(poll.ID)
	defer unsubscribe()

	tally, err := h.votes.Tally(ctx, poll)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "something went wrong"})
		return
	}
	first, err := json.Marshal(tally)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "something went wrong"})
		return
	}

	header := c.Writer.Header()
	header.Set("Content-Type", "text/event-stream")
	header.Set("Cache-Control", "no-cache")
	header.Set("Connection", "keep-alive")
	header.Set("X-Accel-Buffering", "no") // stops nginx-style proxies from buffering
	c.Status(http.StatusOK)

	send := func(data string) {
		fmt.Fprintf(c.Writer, "event: counts\ndata: %s\n\n", data)
		c.Writer.Flush()
	}
	send(string(first)) // the browser sees the current counts immediately

	ping := time.NewTicker(25 * time.Second)
	defer ping.Stop()

	for {
		select {
		case <-ctx.Done(): // the browser went away
			return
		case data := <-updates:
			send(data)
		case <-ping.C:
			fmt.Fprint(c.Writer, ": ping\n\n")
			c.Writer.Flush()
		}
	}
}