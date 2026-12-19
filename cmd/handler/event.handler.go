package handler

import (
	"confera/cmd/models"
	"confera/cmd/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type EventHandler struct {
	EventService *service.EventService
}

func (h *EventHandler) CreateEvent(c *gin.Context) {
	var req models.CreateEventRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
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
	events, err := h.EventService.GetAllEvents(
		c.Request.Context(),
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
