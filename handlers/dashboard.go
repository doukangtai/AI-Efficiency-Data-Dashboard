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

	// Check for mock mode or empty DB
	var count int64
	if h.DB != nil {
		h.DB.Model(&models.TokenUsage{}).Count(&count)
	} else {
		count = 0 // Force mock mode if DB is unavailable
	}

	if count == 0 {
		// Provide high-fidelity mock data for immediate "WOW" effect
		c.JSON(http.StatusOK, gin.H{
			"token_ranking": []models.TokenUsage{
				{UserName: "Alex Chen", TeamName: "前端团队", DailyUsage: 350000, TotalUsage: 1200000, AvatarUrl: "/avatars/avatar_1.png"},
				{UserName: "Jame Tooing", TeamName: "后端团队", DailyUsage: 100000, TotalUsage: 800000, AvatarUrl: "/avatars/avatar_2.png"},
				{UserName: "Bulen Lixe", TeamName: "AI 实验室", DailyUsage: 70000, TotalUsage: 250000, AvatarUrl: "/avatars/avatar_3.png"},
				{UserName: "Brovn Karher", TeamName: "运维团队", DailyUsage: 40000, TotalUsage: 150000, AvatarUrl: "/avatars/avatar_4.png"},
			},
			"pr_silicon": models.PRSiliconMetric{AILines: 3800, HumanLines: 6200},
			"deployments": []models.DeploymentMetric{
				{EnvName: "K8S/Docker", User: "徐伟", DurationSec: 75, Timestamp: time.Now().Add(-1 * time.Hour)},
				{EnvName: "K8S/Docker", User: "李娜", DurationSec: 37, Timestamp: time.Now().Add(-2 * time.Hour)},
				{EnvName: "K8S/Docker", User: "王磊", DurationSec: 80, Timestamp: time.Now().Add(-3 * time.Hour)},
			},
			"team_usage": []models.TeamUsageStats{
				{TeamName: "前端团队", AIUserCount: 15, NonAIUserCount: 5},
				{TeamName: "后端团队", AIUserCount: 22, NonAIUserCount: 8},
				{TeamName: "AI 实验室", AIUserCount: 10, NonAIUserCount: 0},
				{TeamName: "运维团队", AIUserCount: 5, NonAIUserCount: 12},
			},
			"projects": []models.ProjectEfficiency{
				{ProjectName: "凤凰项目", Phase: "需求", AIDays: 1.5, TradDays: 2.2},
				{ProjectName: "凤凰项目", Phase: "设计", AIDays: 2.1, TradDays: 3.5},
				{ProjectName: "凤凰项目", Phase: "编码", AIDays: 3.2, TradDays: 5.8},
				{ProjectName: "凤凰项目", Phase: "测试", AIDays: 1.8, TradDays: 3.1},
				{ProjectName: "凤凰项目", Phase: "端到端", AIDays: 4.5, TradDays: 7.2},
			},
			"server_time":    time.Now().Format("2006-01-02 | 15:04:05 MST"),
			"total_tokens":   "1.8M",
			"avg_pr_silicon": "38%",
		})
		return
	}

	// Fetch daily token ranking
	h.DB.Order("daily_usage desc").Find(&tokenRanking)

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

	if h.DB == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database not connected"})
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
