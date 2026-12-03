package handlers

import (
	"errors"
	"net/http"

	"livepulse/backend/services"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// WSHandler upgrades HTTP connections to WebSockets for live poll results.
type WSHandler struct {
	hub            *services.WSHub
	pollSvc        *services.PollService
	allowedOrigins map[string]bool
	allowAllOrigin bool
}

// NewWSHandler creates a new WSHandler.
func NewWSHandler(hub *services.WSHub, pollSvc *services.PollService, allowedOrigins []string) *WSHandler {
	allowed := make(map[string]bool, len(allowedOrigins))
	allowAll := false
	for _, o := range allowedOrigins {
		if o == "*" {
			allowAll = true
			break
		}
		allowed[o] = true
	}

	return &WSHandler{
		hub:            hub,
		pollSvc:        pollSvc,
		allowedOrigins: allowed,
		allowAllOrigin: allowAll,
	}
}

// ServePollWS handles GET /api/ws/polls/:id and streams live poll results.
func (h *WSHandler) ServePollWS(c *gin.Context) {
	pollID := c.Param("id")
	initialResults, err := h.pollSvc.GetPollResults(c.Request.Context(), pollID)
	if err != nil {
		if errors.Is(err, services.ErrPollNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load poll"})
		return
	}

	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			if h.allowAllOrigin {
				return true
			}
			origin := r.Header.Get("Origin")
			if origin == "" {
				return true
			}
			return h.allowedOrigins[origin]
		},
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	h.hub.RegisterClient(pollID, conn, initialResults)
}
