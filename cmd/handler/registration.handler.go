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

		case errors.Is(err, models.ErrEventNotOpen),
			errors.Is(err, models.ErrEventCapacityReached),
			errors.Is(err, models.ErrAlreadyRegistered):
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
		Message:      "registration submitted and awaiting approval",
		Registration: registration,
	})
}

func (h *RegistrationHandler) UpdateRegistrationStatus(c *gin.Context) {
	eventID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || eventID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid event ID",
		})
		return
	}

	registrationID, err := strconv.ParseInt(c.Param("registration_id"), 10, 64)
	if err != nil || registrationID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid registration ID",
		})
		return
	}

	var req models.UpdateRegistrationStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "status must be accepted or rejected",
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

	registration, err := h.RegistrationService.UpdateRegistrationStatus(
		c.Request.Context(),
		eventID,
		registrationID,
		userID,
		req.Status,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			c.JSON(http.StatusNotFound, gin.H{
				"error": "event or registration not found",
			})

		case errors.Is(err, models.ErrEventNotOwned):
			c.JSON(http.StatusForbidden, gin.H{
				"error": "you are not allowed to manage this event",
			})

		case errors.Is(err, models.ErrRegistrationStatusNotPending):
			c.JSON(http.StatusConflict, gin.H{
				"error": err.Error(),
			})

		case errors.Is(err, models.ErrInvalidRegistrationStatus):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})

		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to update registration status",
			})
		}
		return
	}

	message := "registration rejected"
	if registration.Status == "accepted" {
		message = "registration approved and ticket issued successfully"
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      message,
		"registration": registration,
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
