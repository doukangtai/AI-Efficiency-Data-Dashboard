package models

import (
	"time"
)

// Admin user for the management system
type AdminUser struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Username  string         `gorm:"uniqueIndex;not null" json:"username"`
	Password  string         `gorm:"not null" json:"-"` // Store hashed password
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// Token usage per person (daily leaderboard)
type TokenUsage struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserName     string    `gorm:"index" json:"user_name"`
	TeamName     string    `json:"team_name"`
	DailyUsage   int64     `json:"daily_usage"` // Reset at 0:00
	TotalUsage   int64     `json:"total_usage"`
	AvatarUrl    string    `json:"avatar_url"`
	LastUpdated  time.Time `json:"last_updated"`
}

// PR Silicon content metrics (30 days)
type PRSiliconMetric struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	AILines    int64     `json:"ai_lines"`
	HumanLines int64     `json:"human_lines"`
	Date       time.Time `gorm:"uniqueIndex" json:"date"`
}

// Deployment time tracking
type DeploymentMetric struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	EnvName      string    `json:"env_name"`      // K8S/Docker
	User         string    `json:"user"`          // "徐伟", "李娜", etc.
	DurationSec  int       `json:"duration_sec"`
	Timestamp    time.Time `gorm:"index" json:"timestamp"`
}

// Team AI Usage stats
type TeamUsageStats struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	TeamName         string    `json:"team_name"`
	AIUserCount      int       `json:"ai_user_count"`    // > 10K Token
	NonAIUserCount   int       `json:"non_ai_user_count"`
	Date             time.Time `gorm:"uniqueIndex" json:"date"`
}

// Project Efficiency Estimation
type ProjectEfficiency struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	ProjectName string `gorm:"index" json:"project_name"`
	Phase       string `json:"phase"`      // 需求, 设计, 编码, 测试, 端到端
	AIDays      float64 `json:"ai_days"`
	TradDays    float64 `json:"trad_days"`
	UpdatedBy   string `json:"updated_by"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Global Calibration / Manual Override
type Calibration struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	MetricKey string    `gorm:"uniqueIndex" json:"metric_key"`
	Value     string    `json:"value"`
	UpdatedAt time.Time `json:"updated_at"`
}
