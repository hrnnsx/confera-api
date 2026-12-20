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

type EventDocumentHandler struct {
	DocumentService *service.EventDocumentService
}

func (h *EventDocumentHandler) Upload(c *gin.Context) {
	eventID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || eventID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid event ID",
		})
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "document file is required",
		})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to open document",
		})
		return
	}
	defer file.Close()

	title := c.PostForm("title")
	descriptionValue := c.PostForm("description")

	var description *string
	if descriptionValue != "" {
		description = &descriptionValue
	}

	document, err := h.DocumentService.Upload(
		c.Request.Context(),
		eventID,
		c.GetString("userID"),
		title,
		description,
		fileHeader.Filename,
		fileHeader.Header.Get("Content-Type"),
		fileHeader.Size,
		file,
	)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidDocument):
			c.JSON(http.StatusBadRequest, gin.H{
				"message": err.Error(),
			})

		case errors.Is(err, service.ErrDocumentTooLarge):
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{
				"message": err.Error(),
			})

		case errors.Is(err, sql.ErrNoRows):
			c.JSON(http.StatusNotFound, gin.H{
				"message": "event not found or access denied",
			})

		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "failed to upload event document",
			})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "event document uploaded successfully",
		"document": document,
	})
}

func (h *EventDocumentHandler) GetByEventID(c *gin.Context) {
	eventID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || eventID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid event ID",
		})
		return
	}

	documents, err := h.DocumentService.GetByEventID(
		c.Request.Context(),
		eventID,
		c.GetString("userID"),
		c.GetString("userRole"),
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "event not found or access denied",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to retrieve event documents",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"documents": documents,
	})
}

func (h *EventDocumentHandler) Download(c *gin.Context) {
	documentID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || documentID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid document ID",
		})
		return
	}

	result, err := h.DocumentService.GetDownloadURL(
		c.Request.Context(),
		documentID,
		c.GetString("userID"),
		c.GetString("userRole"),
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "document not found or access denied",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to generate document download URL",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"document": result,
	})
}

func (h *EventDocumentHandler) Delete(c *gin.Context) {
	documentID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || documentID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid document ID",
		})
		return
	}

	err = h.DocumentService.Delete(
		c.Request.Context(),
		documentID,
		c.GetString("userID"),
	)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			c.JSON(http.StatusNotFound, gin.H{
				"message": "document not found or access denied",
			})

		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "failed to delete event document",
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "event document deleted successfully",
	})
}

var _ = models.EventDocumentResponse{}
