package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"livepulse/backend/middleware"
	"livepulse/backend/models"
	"livepulse/backend/services"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// PollHandler handles poll CRUD, voting, and results HTTP endpoints.
type PollHandler struct {
	pollSvc *services.PollService
}

// NewPollHandler creates a new PollHandler.
func NewPollHandler(pollSvc *services.PollService) *PollHandler {
	return &PollHandler{pollSvc: pollSvc}
}

// CreatePoll handles POST /api/polls (authenticated).
func (h *PollHandler) CreatePoll(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	username := c.GetString(middleware.ContextUsernameKey)

	var req models.CreatePollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": formatValidationError(err)})
		return
	}

	poll, err := h.pollSvc.CreatePoll(c.Request.Context(), userID, username, req)
	if err != nil {
		if errors.Is(err, services.ErrValidation) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create poll"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"poll": poll})
}

// ListPolls handles GET /api/polls (public feed).
func (h *PollHandler) ListPolls(c *gin.Context) {
	page, limit := parsePagination(c)
	resp, err := h.pollSvc.ListPolls(c.Request.Context(), page, limit, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list polls"})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// ListMyPolls handles GET /api/polls/mine (authenticated user's polls).
func (h *PollHandler) ListMyPolls(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	page, limit := parsePagination(c)
	resp, err := h.pollSvc.ListPolls(c.Request.Context(), page, limit, &userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list user polls"})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// GetPoll handles GET /api/polls/:id (public).
func (h *PollHandler) GetPoll(c *gin.Context) {
	pollID := c.Param("id")
	results, err := h.pollSvc.GetPollResults(c.Request.Context(), pollID)
	if err != nil {
		handlePollServiceError(c, err)
		return
	}

	voterKey, _ := resolveVoterIdentity(c, "")
	hasVoted, _ := h.pollSvc.HasUserVoted(c.Request.Context(), pollID, voterKey)

	c.JSON(http.StatusOK, gin.H{
		"poll":      results,
		"has_voted": hasVoted,
	})
}

// GetResults handles GET /api/polls/:id/results (public, powered by Redis live counters).
func (h *PollHandler) GetResults(c *gin.Context) {
	pollID := c.Param("id")
	results, err := h.pollSvc.GetPollResults(c.Request.Context(), pollID)
	if err != nil {
		handlePollServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, results)
}

// Vote handles POST /api/polls/:id/vote (supports authenticated users and guest voters with duplicate prevention).
func (h *PollHandler) Vote(c *gin.Context) {
	pollID := c.Param("id")

	var req models.CastVoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": formatValidationError(err)})
		return
	}

	optionIDs := req.OptionIDs
	if len(optionIDs) == 0 && strings.TrimSpace(req.OptionID) != "" {
		optionIDs = []string{strings.TrimSpace(req.OptionID)}
	}
	if len(optionIDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "option_ids or option_id is required"})
		return
	}

	voterKey, userID := resolveVoterIdentity(c, req.VoterID)

	results, err := h.pollSvc.CastVote(c.Request.Context(), pollID, userID, voterKey, c.ClientIP(), optionIDs)
	if err != nil {
		handlePollServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "vote recorded",
		"results": results,
	})
}

// ClosePoll handles PATCH /api/polls/:id/close (authenticated poll owner only).
func (h *PollHandler) ClosePoll(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	results, err := h.pollSvc.ClosePoll(c.Request.Context(), c.Param("id"), userID)
	if err != nil {
		handlePollServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "poll closed",
		"results": results,
	})
}

// DeletePoll handles DELETE /api/polls/:id (authenticated poll owner only).
func (h *PollHandler) DeletePoll(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	if err := h.pollSvc.DeletePoll(c.Request.Context(), c.Param("id"), userID); err != nil {
		handlePollServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "poll deleted"})
}

func resolveVoterIdentity(c *gin.Context, bodyVoterID string) (string, *primitive.ObjectID) {
	if uid, ok := middleware.GetUserID(c); ok {
		return "user:" + uid.Hex(), &uid
	}

	voterID := strings.TrimSpace(bodyVoterID)
	if voterID == "" {
		voterID = strings.TrimSpace(c.GetHeader("X-Voter-ID"))
	}
	if voterID != "" {
		return "guest:" + voterID, nil
	}

	return "ip:" + c.ClientIP(), nil
}

func parsePagination(c *gin.Context) (int64, int64) {
	page, err := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 64)
	if err != nil || page < 1 {
		page = 1
	}
	limit, err := strconv.ParseInt(c.DefaultQuery("limit", "12"), 10, 64)
	if err != nil || limit < 1 || limit > 50 {
		limit = 12
	}
	return page, limit
}

func handlePollServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrPollNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrValidation):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrAlreadyVoted):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrPollClosed), errors.Is(err, services.ErrPollExpired):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrAuthRequired):
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrUnauthorized):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

func formatValidationError(err error) string {
	return err.Error()
}
