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

type RegistrationHandler struct {
	RegistrationService *service.RegistrationService
}

func (h *RegistrationHandler) CreateRegistration(c *gin.Context) {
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

	registration, err := h.RegistrationService.CreateRegistration(
		c.Request.Context(),
		eventID,
		userID,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			c.JSON(http.StatusNotFound, gin.H{
				"error": "event not found",
			})

		case errors.Is(err, models.ErrEventNotOpen):
			c.JSON(http.StatusConflict, gin.H{
				"error": err.Error(),
			})

		case errors.Is(err, models.ErrEventCapacityReached):
			c.JSON(http.StatusConflict, gin.H{
				"error": err.Error(),
			})

		case errors.Is(err, models.ErrAlreadyRegistered):
			c.JSON(http.StatusConflict, gin.H{
				"error": err.Error(),
			})

		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to register for event",
			})
		}
		return
	}

	c.JSON(http.StatusCreated, models.CreateRegistrationResponse{
		Message:      "registration created and ticket issued successfully",
		Registration: registration,
	})
}

func (h *RegistrationHandler) GetMyRegistrations(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	registrations, err := h.RegistrationService.GetMyRegistrations(
		c.Request.Context(),
		userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to retrieve registrations",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"registrations": registrations,
	})
}

func (h *RegistrationHandler) GetRegistrationByID(c *gin.Context) {
	registrationID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || registrationID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid registration ID",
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

	registration, err := h.RegistrationService.GetRegistrationByID(
		c.Request.Context(),
		registrationID,
		userID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "registration not found",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to retrieve registration",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"registration": registration,
	})
}

func (h *RegistrationHandler) GetEventRegistrations(c *gin.Context) {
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

	registrations, err := h.RegistrationService.GetEventRegistrations(
		c.Request.Context(),
		eventID,
		userID,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			c.JSON(http.StatusNotFound, gin.H{
				"error": "event not found",
			})

		case errors.Is(err, models.ErrEventNotOwned):
			c.JSON(http.StatusForbidden, gin.H{
				"error": "you are not allowed to manage this event",
			})

		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to retrieve event registrations",
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"registrations": registrations,
	})
}

func (h *RegistrationHandler) CheckIn(c *gin.Context) {
	var req models.CheckInRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "QR token is required",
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

	result, err := h.RegistrationService.CheckIn(
		c.Request.Context(),
		req.QRToken,
		userID,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows),
			errors.Is(err, models.ErrTicketNotFound):
			c.JSON(http.StatusNotFound, gin.H{
				"error": "valid ticket not found",
			})

		case errors.Is(err, models.ErrTicketAlreadyCheckedIn):
			c.JSON(http.StatusConflict, gin.H{
				"error": err.Error(),
			})

		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to check in participant",
			})
		}
		return
	}

	c.JSON(http.StatusOK, result)
}
