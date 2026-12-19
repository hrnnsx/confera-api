package handler

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"confera/cmd/models"
	"confera/cmd/service"

	"github.com/gin-gonic/gin"
)

type EventHandler struct {
	EventService *service.EventService
}

func (h *EventHandler) CreateEvent(c *gin.Context) {
	var req models.CreateEventRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	userID := c.GetString("userID")

	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	eventID, err := h.EventService.CreateEvent(
		c.Request.Context(),
		req,
		userID,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "event created successfully",
		"event_id": eventID,
	})
}

func (h *EventHandler) GetAllEvents(c *gin.Context) {
	userRole := c.GetString("userRole")

	if userRole == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	events, err := h.EventService.GetAllEvents(
		c.Request.Context(),
		userRole,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to retrieve events",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"events": events,
	})
}

func (h *EventHandler) GetEventByID(c *gin.Context) {
	eventID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || eventID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid event ID",
		})
		return
	}

	userRole := c.GetString("userRole")

	if userRole == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	event, err := h.EventService.GetEventByID(
		c.Request.Context(),
		eventID,
		userRole,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "event not found",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to retrieve event",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"event": event,
	})
}
