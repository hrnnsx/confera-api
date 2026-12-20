package handler

import (
	"database/sql"
	"errors"
	"net/http"

	"confera/cmd/models"
	"confera/cmd/service"

	"github.com/gin-gonic/gin"
)

type AgendaHandler struct {
	AgendaService *service.AgendaService
}

func NewAgendaHandler(agendaService *service.AgendaService) *AgendaHandler {
	return &AgendaHandler{
		AgendaService: agendaService,
	}
}

func (h *AgendaHandler) CreateAgenda(c *gin.Context) {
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

	var req models.CreateAgendaRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	agendaID, err := h.AgendaService.CreateAgenda(
		c.Request.Context(),
		eventID,
		userID,
		userRole,
		req,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidAgendaInput),
			errors.Is(err, service.ErrInvalidAgendaTitle),
			errors.Is(err, service.ErrInvalidAgendaDuration),
			errors.Is(err, service.ErrInvalidAgendaSession):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, models.ErrEventNotOwned),
			errors.Is(err, models.ErrEventStatusNotAllowed):
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		case errors.Is(err, sql.ErrNoRows):
			c.JSON(http.StatusNotFound, gin.H{"error": "event or session not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create agenda"})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":   "agenda created successfully",
		"agenda_id": agendaID,
	})
}

func (h *AgendaHandler) GetAgendasByEvent(c *gin.Context) {
	eventID, err := parseSessionParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	agendas, err := h.AgendaService.GetAgendasByEvent(c.Request.Context(), eventID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve agendas"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"agendas": agendas,
	})
}

func (h *AgendaHandler) GetAgendaByID(c *gin.Context) {
	agendaID, err := parseSessionParam(c, "agenda_id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	agenda, err := h.AgendaService.GetAgendaByID(c.Request.Context(), agendaID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "agenda not found"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve agenda"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"agenda": agenda,
	})
}

func (h *AgendaHandler) UpdateAgenda(c *gin.Context) {
	eventID, err := parseSessionParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	agendaID, err := parseSessionParam(c, "agenda_id")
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

	var req models.UpdateAgendaRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = h.AgendaService.UpdateAgenda(
		c.Request.Context(),
		eventID,
		agendaID,
		userID,
		userRole,
		req,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidAgendaInput),
			errors.Is(err, service.ErrInvalidAgendaTitle),
			errors.Is(err, service.ErrInvalidAgendaDuration),
			errors.Is(err, service.ErrInvalidAgendaSession):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, models.ErrEventNotOwned),
			errors.Is(err, models.ErrEventStatusNotAllowed):
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		case errors.Is(err, sql.ErrNoRows):
			c.JSON(http.StatusNotFound, gin.H{"error": "agenda or event not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update agenda"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "agenda updated successfully",
	})
}

func (h *AgendaHandler) DeleteAgenda(c *gin.Context) {
	eventID, err := parseSessionParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	agendaID, err := parseSessionParam(c, "agenda_id")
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

	err = h.AgendaService.DeleteAgenda(
		c.Request.Context(),
		eventID,
		agendaID,
		userID,
		userRole,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidAgendaInput):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, models.ErrEventNotOwned),
			errors.Is(err, models.ErrEventStatusNotAllowed):
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		case errors.Is(err, sql.ErrNoRows):
			c.JSON(http.StatusNotFound, gin.H{"error": "agenda or event not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete agenda"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "agenda deleted successfully",
	})
}
