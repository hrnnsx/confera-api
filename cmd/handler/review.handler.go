package handler

import (
	"errors"
	"net/http"
	"strconv"

	"confera/cmd/models"
	"confera/cmd/service"

	"github.com/gin-gonic/gin"
)

type ReviewHandler struct {
	ReviewService *service.ReviewService
}

func (h *ReviewHandler) CreateReview(c *gin.Context) {
	var req models.CreateReviewRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request body",
			"error":   err.Error(),
		})
		return
	}

	userID := c.GetString("userID")

	review, err := h.ReviewService.CreateReview(
		c.Request.Context(),
		userID,
		req,
	)
	if err != nil {
		switch {
		case errors.Is(err, models.ErrInvalidReview):
			c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		case errors.Is(err, models.ErrRegistrationNotFound):
			c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
		case errors.Is(err, models.ErrEventNotCompleted):
			c.JSON(http.StatusConflict, gin.H{"message": err.Error()})
		case errors.Is(err, models.ErrReviewAlreadyExists):
			c.JSON(http.StatusConflict, gin.H{"message": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "failed to create review",
			})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "review created successfully",
		"review":  review,
	})
}

func (h *ReviewHandler) GetMyReviews(c *gin.Context) {
	userID := c.GetString("userID")

	reviews, err := h.ReviewService.GetMyReviews(
		c.Request.Context(),
		userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to retrieve reviews",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"reviews": reviews,
	})
}

func (h *ReviewHandler) GetEventReviews(c *gin.Context) {
	eventID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || eventID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid event ID",
		})
		return
	}

	userID := c.GetString("userID")

	reviews, err := h.ReviewService.GetEventReviews(
		c.Request.Context(),
		eventID,
		userID,
	)
	if err != nil {
		switch {
		case errors.Is(err, models.ErrInvalidReview):
			c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		case errors.Is(err, models.ErrReviewNotAllowed):
			c.JSON(http.StatusForbidden, gin.H{"message": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "failed to retrieve event reviews",
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"reviews": reviews,
	})
}

func (h *ReviewHandler) UpdateReview(c *gin.Context) {
	reviewID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || reviewID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid review ID",
		})
		return
	}

	var req models.UpdateReviewRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request body",
			"error":   err.Error(),
		})
		return
	}

	userID := c.GetString("userID")

	review, err := h.ReviewService.UpdateReview(
		c.Request.Context(),
		reviewID,
		userID,
		req,
	)
	if err != nil {
		switch {
		case errors.Is(err, models.ErrInvalidReview):
			c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		case errors.Is(err, models.ErrReviewNotFound):
			c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "failed to update review",
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "review updated successfully",
		"review":  review,
	})
}

func (h *ReviewHandler) DeleteReview(c *gin.Context) {
	reviewID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || reviewID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid review ID",
		})
		return
	}

	userID := c.GetString("userID")

	err = h.ReviewService.DeleteReview(
		c.Request.Context(),
		reviewID,
		userID,
	)
	if err != nil {
		switch {
		case errors.Is(err, models.ErrInvalidReview):
			c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		case errors.Is(err, models.ErrReviewNotFound):
			c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "failed to delete review",
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "review deleted successfully",
	})
}
