package handler

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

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

func (h *EventHandler) UpdateEvent(c *gin.Context) {
	eventID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || eventID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid event ID",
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

	var req models.UpdateEventRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	err = h.EventService.UpdateEvent(
		c.Request.Context(),
		eventID,
		userID,
		req,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "event not found",
			})
			return
		}

		if errors.Is(err, models.ErrEventNotOwned) {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "you are not allowed to update this event",
			})
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		if errors.Is(err, models.ErrEventCapacityBelowRegistrations) {
			c.JSON(http.StatusConflict, gin.H{
				"error": err.Error(),
			})
			return
		}

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "event updated successfully",
	})
}

func (h *EventHandler) DeleteEvent(c *gin.Context) {
	eventID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || eventID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid event ID",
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

	err = h.EventService.DeleteEvent(
		c.Request.Context(),
		eventID,
		userID,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "event not found",
			})
			return
		}

		if errors.Is(err, models.ErrEventNotOwned) {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "you are not allowed to delete this event",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to delete event",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "event deleted successfully",
	})
}

func (h *EventHandler) CompleteEvent(c *gin.Context) {
	eventID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || eventID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid event ID",
		})
		return
	}

	err = h.EventService.CompleteEvent(
		c.Request.Context(),
		eventID,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "event not found",
			})
			return
		}

		if errors.Is(err, models.ErrEventAlreadyCompleted) {
			c.JSON(http.StatusConflict, gin.H{
				"error": "event is already completed",
			})
			return
		}

		if errors.Is(err, models.ErrEventCancelled) {
			c.JSON(http.StatusConflict, gin.H{
				"error": "cancelled event cannot be completed",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to complete event",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "event completed successfully",
	})
}

func (h *EventHandler) UpdateEventStatus(c *gin.Context) {
	eventID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || eventID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid event ID",
		})
		return
	}

	var req models.UpdateEventStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request body",
		})
		return
	}

	userID := c.GetString("userID")
	userRole := c.GetString("userRole")

	err = h.EventService.UpdateEventStatus(
		c.Request.Context(),
		eventID,
		userID,
		userRole,
		req.Status,
	)

	if err != nil {
		switch {
		case errors.Is(err, models.ErrInvalidEventStatus):
			c.JSON(http.StatusBadRequest, gin.H{
				"message": err.Error(),
			})

		case errors.Is(err, models.ErrInvalidStatusTransition):
			c.JSON(http.StatusConflict, gin.H{
				"message": err.Error(),
			})

		case errors.Is(err, models.ErrEventStatusNotAllowed):
			c.JSON(http.StatusForbidden, gin.H{
				"message": err.Error(),
			})

		case errors.Is(err, sql.ErrNoRows):
			c.JSON(http.StatusNotFound, gin.H{
				"message": "event not found",
			})

		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "failed to update event status",
			})
		}

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "event status updated successfully",
		"status":  strings.TrimSpace(strings.ToLower(req.Status)),
	})
}
