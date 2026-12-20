package handler

import (
	"errors"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"confera/cmd/repository"
	"confera/cmd/service"

	"github.com/gin-gonic/gin"
)

type CertificateHandler struct {
	CertificateService *service.CertificateService
}

func (h *CertificateHandler) Issue(c *gin.Context) {
	userID := c.GetString("userID")

	registrationID, err := strconv.ParseInt(
		c.PostForm("registration_id"),
		10,
		64,
	)
	if err != nil || registrationID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid registration_id",
		})
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "certificate PDF file is required",
		})
		return
	}

	if !strings.EqualFold(filepath.Ext(fileHeader.Filename), ".pdf") {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "certificate file must be PDF",
		})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to open certificate file",
		})
		return
	}
	defer file.Close()

	certificate, err := h.CertificateService.Issue(
		c.Request.Context(),
		userID,
		registrationID,
		file,
		fileHeader.Filename,
		fileHeader.Header.Get("Content-Type"),
	)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrCertificateAlreadyExists):
			c.JSON(http.StatusConflict, gin.H{
				"message": err.Error(),
			})
		case errors.Is(err, repository.ErrCertificateNotEligible):
			c.JSON(http.StatusForbidden, gin.H{
				"message": err.Error(),
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "failed to issue certificate",
				"error":   err.Error(),
			})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":     "certificate issued successfully",
		"certificate": certificate,
	})
}

func (h *CertificateHandler) GetMyCertificates(c *gin.Context) {
	certificates, err := h.CertificateService.GetMyCertificates(
		c.Request.Context(),
		c.GetString("userID"),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to get certificates",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"certificates": certificates,
	})
}

func (h *CertificateHandler) GetMyCertificateDownloadURL(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid certificate id",
		})
		return
	}

	downloadURL, certificate, err :=
		h.CertificateService.GetMyCertificateDownloadURL(
			c.Request.Context(),
			c.GetString("userID"),
			id,
		)

	if err != nil {
		if errors.Is(err, repository.ErrCertificateNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "certificate not found",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to create certificate download URL",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"certificate": gin.H{
			"id":                 certificate.ID,
			"certificate_number": certificate.CertificateNumber,
			"download_url":       downloadURL,
		},
	})
}

func (h *CertificateHandler) Verify(c *gin.Context) {
	code := strings.TrimSpace(c.Param("code"))

	result, err := h.CertificateService.Verify(
		c.Request.Context(),
		code,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to verify certificate",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"certificate": result,
	})
}
