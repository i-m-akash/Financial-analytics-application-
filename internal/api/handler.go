package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"mf-analytics/internal/repository"
	"mf-analytics/internal/service"
)

type Handler struct {
	repo        repository.Repository
	syncService *service.SyncService
}

func NewHandler(repo repository.Repository, syncService *service.SyncService) *Handler {
	return &Handler{
		repo:        repo,
		syncService: syncService,
	}
}

func (h *Handler) GetFunds(c *gin.Context) {
	category := c.Query("category")
	amc := c.Query("amc")

	funds, err := h.repo.GetFunds(c.Request.Context(), category, amc)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, funds)
}

func (h *Handler) GetFundByCode(c *gin.Context) {
	codeStr := c.Param("code")
	code, err := strconv.Atoi(codeStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid scheme code"})
		return
	}

	fund, err := h.repo.GetFundByCode(c.Request.Context(), code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if fund == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "fund not found"})
		return
	}

	latestNAV, _ := h.repo.GetLatestNAV(c.Request.Context(), code)
	c.JSON(http.StatusOK, gin.H{
		"metadata":   fund,
		"latest_nav": latestNAV,
	})
}

func (h *Handler) GetAnalytics(c *gin.Context) {
	codeStr := c.Param("code")
	code, err := strconv.Atoi(codeStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid scheme code"})
		return
	}
	window := c.DefaultQuery("window", "3Y")

	analytics, err := h.repo.GetAnalytics(c.Request.Context(), code, window)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if analytics == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "analytics not found for this window"})
		return
	}
	c.JSON(http.StatusOK, analytics)
}

func (h *Handler) GetRankedFunds(c *gin.Context) {
	category := c.Query("category")
	if category == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "category is required"})
		return
	}
	window := c.DefaultQuery("window", "3Y")
	sortBy := c.DefaultQuery("sort_by", "median_return")
	limitStr := c.DefaultQuery("limit", "5")
	limit, _ := strconv.Atoi(limitStr)

	results, err := h.repo.GetRankedFunds(c.Request.Context(), category, window, sortBy, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, results)
}

func (h *Handler) TriggerSync(c *gin.Context) {
	h.syncService.TriggerSync(c.Request.Context())
	c.JSON(http.StatusAccepted, gin.H{"status": "sync triggered"})
}

func (h *Handler) GetSyncStatus(c *gin.Context) {
	c.JSON(http.StatusOK, h.syncService.GetStatus())
}
