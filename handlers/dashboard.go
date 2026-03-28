package handlers

import (
	"net/http"
	"time"

	"AI-Efficiency-Data-Dashboard/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type DashboardHandler struct {
	DB *gorm.DB
}

// GetDashboardStats returns all metrics for the dashboard
func (h *DashboardHandler) GetDashboardStats(c *gin.Context) {
	var tokenRanking []models.TokenUsage
	var prMetrics models.PRSiliconMetric
	var deployments []models.DeploymentMetric
	var teamUsage []models.TeamUsageStats
	var projects []models.ProjectEfficiency

	// Fetch daily token ranking
	h.DB.Order("daily_usage desc").Limit(10).Find(&tokenRanking)

	// Fetch latest PR Silicon stats
	h.DB.Order("date desc").First(&prMetrics)

	// Fetch recent deployment times (last 24h)
	h.DB.Where("timestamp > ?", time.Now().Add(-24*time.Hour)).Find(&deployments)

	// Fetch team usage stats
	h.DB.Order("date desc").Find(&teamUsage)

	// Fetch project efficiency (for carousel)
	h.DB.Find(&projects)

	c.JSON(http.StatusOK, gin.H{
		"token_ranking":  tokenRanking,
		"pr_silicon":     prMetrics,
		"deployments":    deployments,
		"team_usage":     teamUsage,
		"projects":       projects,
		"server_time":    time.Now().Format("2006-01-02 | 15:04:05 MST"),
		"total_tokens":   "1.8M", // Mocked for now
		"avg_pr_silicon": "38%",  // Mocked for now
	})
}

// ReportDeployment hook for scripts
func (h *DashboardHandler) ReportDeployment(c *gin.Context) {
	var input struct {
		EnvName     string `json:"env_name" binding:"required"`
		User        string `json:"user" binding:"required"`
		DurationSec int    `json:"duration_sec" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	metric := models.DeploymentMetric{
		EnvName:     input.EnvName,
		User:        input.User,
		DurationSec: input.DurationSec,
		Timestamp:   time.Now(),
	}

	if err := h.DB.Create(&metric).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save metric"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}
