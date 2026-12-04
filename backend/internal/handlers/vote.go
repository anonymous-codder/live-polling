package handlers

import (
	"errors"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"

	"polling/internal/services"
)

type VoteHandler struct {
	svc *services.VoteService
}

func NewVoteHandler(svc *services.VoteService) *VoteHandler {
	return &VoteHandler{svc: svc}
}

// The browser makes up a random ID; we only accept a sensible-looking one.
var voterIDPattern = regexp.MustCompile(`^[A-Za-z0-9-]{16,64}$`)

type voteReq struct {
	Option *int `json:"option" binding:"required"`
}

func voterKey(c *gin.Context) (string, bool) {
	id := c.GetHeader("X-Voter-ID")
	if !voterIDPattern.MatchString(id) {
		return "", false
	}
	return id, true
}

func (h *VoteHandler) Vote(c *gin.Context) {
	key, ok := voterKey(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "a valid X-Voter-ID header is required"})
		return
	}
	var req voteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "option is required"})
		return
	}
	tally, err := h.svc.Vote(c.Request.Context(), c.Param("id"), *req.Option, key)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, tally)
}

func (h *VoteHandler) Results(c *gin.Context) {
	id := c.Param("id")
	tally, err := h.svc.Results(c.Request.Context(), id)
	if err != nil {
		h.fail(c, err)
		return
	}
	resp := gin.H{"counts": tally.Counts, "total": tally.Total, "myVote": nil}
	if key, ok := voterKey(c); ok {
		if my, err := h.svc.MyVote(c.Request.Context(), id, key); err == nil && my != nil {
			resp["myVote"] = *my
		}
	}
	c.JSON(http.StatusOK, resp)
}

func (h *VoteHandler) fail(c *gin.Context, err error) {
	var ve *services.ValidationError
	switch {
	case errors.As(err, &ve):
		c.JSON(http.StatusBadRequest, gin.H{"error": ve.Msg})
	case errors.Is(err, services.ErrPollNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "poll not found"})
	case errors.Is(err, services.ErrPollClosed):
		c.JSON(http.StatusConflict, gin.H{"error": "this poll is closed"})
	case errors.Is(err, services.ErrAlreadyVoted):
		c.JSON(http.StatusConflict, gin.H{"error": "you have already voted on this poll"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "something went wrong"})
	}
}