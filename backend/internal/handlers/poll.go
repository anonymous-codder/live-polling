package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"polling/internal/services"
)

type PollHandler struct {
	svc *services.PollService
}

func NewPollHandler(svc *services.PollService) *PollHandler {
	return &PollHandler{svc: svc}
}

type createPollReq struct {
	Question string   `json:"question" binding:"required,min=3,max=200"`
	Options  []string `json:"options" binding:"required,min=2,max=10,dive,required,max=100"`
}

func (h *PollHandler) Create(c *gin.Context) {
	var req createPollReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "a question (3-200 characters) and 2 to 10 options (up to 100 characters each) are required"})
		return
	}
	poll, err := h.svc.Create(c.Request.Context(), c.GetString("userID"), req.Question, req.Options)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, poll)
}

func (h *PollHandler) Get(c *gin.Context) {
	poll, err := h.svc.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, poll)
}

func (h *PollHandler) Mine(c *gin.Context) {
	polls, err := h.svc.ListByOwner(c.Request.Context(), c.GetString("userID"))
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, polls)
}

func (h *PollHandler) Close(c *gin.Context) {
	if err := h.svc.Close(c.Request.Context(), c.Param("id"), c.GetString("userID")); err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"closed": true})
}

func (h *PollHandler) Delete(c *gin.Context) {
	if err := h.svc.Delete(c.Request.Context(), c.Param("id"), c.GetString("userID")); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// fail turns a service error into the right HTTP status.
func (h *PollHandler) fail(c *gin.Context, err error) {
	var ve *services.ValidationError
	switch {
	case errors.As(err, &ve):
		c.JSON(http.StatusBadRequest, gin.H{"error": ve.Msg})
	case errors.Is(err, services.ErrPollNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "poll not found"})
	case errors.Is(err, services.ErrForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": "you do not own this poll"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "something went wrong"})
	}
}