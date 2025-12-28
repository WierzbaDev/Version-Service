package version

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Check(c *gin.Context) {
	platform := c.Query("platform")
	current := c.Query("currentVersion")

	if platform == "" || current == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing params"})
		return
	}

	result, err := h.service.Check(platform, current)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "platform not found"})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handler) Upsert(c *gin.Context) {
	var req UpsertVersionRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.service.UpsertVersion(AppVersion{
		Platform:            req.Platform,
		LatestVersion:       req.LatestVersion,
		MinSupportedVersion: req.MinSupportedVersion,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) Update(c *gin.Context) {
	var req UpsertVersionRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.service.UpdateVersion(AppVersion{
		Platform:            req.Platform,
		LatestVersion:       req.LatestVersion,
		MinSupportedVersion: req.MinSupportedVersion,
	})

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "platform not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) Delete(c *gin.Context) {
	platform := c.Param("platform")

	if platform == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing platform param"})
		return
	}

	err := h.service.DeleteVersion(platform)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "platform not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}
