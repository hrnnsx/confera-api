package handler

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"confera/cmd/models"
	"confera/cmd/repository"
	"confera/cmd/service"

	"github.com/gin-gonic/gin"
)

type SessionHandler struct {
	SessionService *service.SessionService
}

func NewSessionHandler(sessionService *service.SessionService) *SessionHandler {
	return &SessionHandler{
		SessionService: sessionService,
	}
}

func parseSessionParam(c *gin.Context, key string) (int64, error) {
	id, err := strconv.ParseInt(c.Param(key), 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid " + key)
	}

	return id, nil
}

func (h *SessionHandler) CreateSession(c *gin.Context) {
	eventID, err := parseSessionParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("userID")
	userRole := c.GetString("userRole")

	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req models.CreateSessionRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sessionID, err := h.SessionService.CreateSession(
		c.Request.Context(),
		eventID,
		userID,
		userRole,
		req,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidSessionInput),
			errors.Is(err, service.ErrInvalidSessionTitle),
			errors.Is(err, service.ErrInvalidSessionDuration),
			errors.Is(err, service.ErrInvalidSpeakerID),
			errors.Is(err, service.ErrInvalidSpeakerRole),
			errors.Is(err, repository.ErrSpeakerNotInEvent):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, models.ErrEventNotOwned),
			errors.Is(err, models.ErrEventStatusNotAllowed):
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		case errors.Is(err, sql.ErrNoRows):
			c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create session"})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":    "session created successfully",
		"session_id": sessionID,
	})
}

func (h *SessionHandler) GetSessionsByEvent(c *gin.Context) {
	eventID, err := parseSessionParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sessions, err := h.SessionService.GetSessionsByEvent(c.Request.Context(), eventID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve sessions"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"sessions": sessions,
	})
}

func (h *SessionHandler) GetSessionByID(c *gin.Context) {
	sessionID, err := parseSessionParam(c, "session_id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	session, err := h.SessionService.GetSessionByID(c.Request.Context(), sessionID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"session": session,
	})
}

func (h *SessionHandler) UpdateSession(c *gin.Context) {
	eventID, err := parseSessionParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sessionID, err := parseSessionParam(c, "session_id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("userID")
	userRole := c.GetString("userRole")

	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req models.UpdateSessionRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = h.SessionService.UpdateSession(
		c.Request.Context(),
		eventID,
		sessionID,
		userID,
		userRole,
		req,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidSessionInput),
			errors.Is(err, service.ErrInvalidSessionTitle),
			errors.Is(err, service.ErrInvalidSessionDuration):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, models.ErrEventNotOwned),
			errors.Is(err, models.ErrEventStatusNotAllowed):
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		case errors.Is(err, sql.ErrNoRows):
			c.JSON(http.StatusNotFound, gin.H{"error": "session or event not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update session"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "session updated successfully",
	})
}

func (h *SessionHandler) DeleteSession(c *gin.Context) {
	eventID, err := parseSessionParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sessionID, err := parseSessionParam(c, "session_id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("userID")
	userRole := c.GetString("userRole")

	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	err = h.SessionService.DeleteSession(
		c.Request.Context(),
		eventID,
		sessionID,
		userID,
		userRole,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidSessionInput):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, models.ErrEventNotOwned),
			errors.Is(err, models.ErrEventStatusNotAllowed):
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		case errors.Is(err, sql.ErrNoRows):
			c.JSON(http.StatusNotFound, gin.H{"error": "session or event not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete session"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "session deleted successfully",
	})
}

func (h *SessionHandler) AddSessionSpeaker(c *gin.Context) {
	eventID, err := parseSessionParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sessionID, err := parseSessionParam(c, "session_id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("userID")
	userRole := c.GetString("userRole")

	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req models.SessionSpeakerRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = h.SessionService.AddSessionSpeaker(
		c.Request.Context(),
		eventID,
		sessionID,
		userID,
		userRole,
		req,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidSessionInput),
			errors.Is(err, service.ErrInvalidSpeakerID),
			errors.Is(err, service.ErrInvalidSpeakerRole),
			errors.Is(err, repository.ErrSpeakerNotInEvent):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, models.ErrEventNotOwned),
			errors.Is(err, models.ErrEventStatusNotAllowed):
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to add session speaker"})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "speaker added to session successfully",
	})
}

func (h *SessionHandler) RemoveSessionSpeaker(c *gin.Context) {
	eventID, err := parseSessionParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sessionID, err := parseSessionParam(c, "session_id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	speakerID, err := parseSessionParam(c, "speaker_id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("userID")
	userRole := c.GetString("userRole")

	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	err = h.SessionService.RemoveSessionSpeaker(
		c.Request.Context(),
		eventID,
		sessionID,
		speakerID,
		userID,
		userRole,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidSessionInput):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, models.ErrEventNotOwned),
			errors.Is(err, models.ErrEventStatusNotAllowed):
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		case errors.Is(err, sql.ErrNoRows):
			c.JSON(http.StatusNotFound, gin.H{"error": "session speaker not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to remove session speaker"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "speaker removed from session successfully",
	})
}
