package main

import (
	"fmt"
	"log"
	"time"

	"AI-Efficiency-Data-Dashboard/db"
	"AI-Efficiency-Data-Dashboard/models"
)

func main() {
	database := db.InitDB()
	if database == nil {
		log.Fatal("Could not connect to PostgreSQL. Please ensure the database 'ai_dashboard' exists and the credentials are correct.")
	}

	// Truncate tables to ensure a fresh, consistent seed state
	database.Exec("TRUNCATE TABLE token_usages RESTART IDENTITY CASCADE")
	database.Exec("TRUNCATE TABLE pr_silicon_metrics RESTART IDENTITY CASCADE")
	database.Exec("TRUNCATE TABLE deployment_metrics RESTART IDENTITY CASCADE")
	database.Exec("TRUNCATE TABLE team_usage_stats RESTART IDENTITY CASCADE")
	database.Exec("TRUNCATE TABLE project_efficiencies RESTART IDENTITY CASCADE")

	// 1. Seed Token Ranking (30 Users)
	avatars := []string{
		"/avatars/avatar_1.png",
		"/avatars/avatar_2.png",
		"/avatars/avatar_3.png",
		"/avatars/avatar_4.png",
		"/avatars/avatar_5.png",
	}
	for i := 1; i <= 30; i++ {
		name := fmt.Sprintf("User_%d", i)
		daily := 30000 + int64(i*10000) + (time.Now().UnixNano() % 5000)
		database.Create(&models.TokenUsage{
			UserName:    name,
			TeamName:    []string{"前端团队", "后端团队", "AI 实验室", "运维团队"}[i%4],
			DailyUsage:  daily,
			TotalUsage:  daily * int64(10+(i%5)),
			AvatarUrl:   avatars[i%5],
			LastUpdated: time.Now(),
		})
	}

	// 2. Seed PR Silicon (Last 30 Days - 30 records)
	for i := 0; i < 30; i++ {
		database.Create(&models.PRSiliconMetric{
			AILines:    3000 + int64(i*100) + (time.Now().UnixNano() % 500),
			HumanLines: 5000 + int64(i*50) + (time.Now().UnixNano() % 300),
			Date:       time.Now().AddDate(0, 0, -i),
		})
	}

	// 3. Seed Deployment Metrics (30 records in last 24h)
	envs := []string{"K8S/Docker", "VSCode/Remote", "DevContainer"}
	for i := 1; i <= 30; i++ {
		database.Create(&models.DeploymentMetric{
			EnvName:     envs[i%3],
			User:        fmt.Sprintf("Dev_%d", i),
			DurationSec: 20 + (i * 5) + (time.Now().Nanosecond() % 15),
			Timestamp:   time.Now().Add(-time.Duration(i*45) * time.Minute),
		})
	}

	// 4. Seed Project Efficiency (~30 records: 6 projects * 5 phases)
	projects := []string{"凤凰项目", "雷霆系统", "星火计划", "云海平台", "深蓝AI", "极速引擎"}
	phases := []string{"需求", "设计", "编码", "测试", "端到端"}
	for _, proj := range projects {
		for _, ph := range phases {
			database.Create(&models.ProjectEfficiency{
				ProjectName: proj,
				Phase:       ph,
				AIDays:      1.0 + float64(time.Now().UnixNano()%10)/2.0,
				TradDays:    2.0 + float64(time.Now().UnixNano()%15)/2.0,
				UpdatedAt:   time.Now(),
			})
		}
	}

	// 5. Seed Team Usage Stats (Last 7 days * 4 teams = 28 records)
	teamNames := []string{"前端团队", "后端团队", "AI 实验室", "运维团队"}
	for i := 0; i < 7; i++ {
		for _, team := range teamNames {
			database.Create(&models.TeamUsageStats{
				TeamName:       team,
				AIUserCount:    10 + i + (time.Now().Nanosecond() % 5),
				NonAIUserCount: 5 + (time.Now().Nanosecond() % 8),
				Date:           time.Now().AddDate(0, 0, -i),
			})
		}
	}

	// 6. Seed Calibration (Initial Offsets)
	calibrations := []models.Calibration{
		{MetricKey: "total_tokens", Value: "1.8M"},
		{MetricKey: "avg_pr_silicon", Value: "38%"},
		{MetricKey: "active_projects", Value: "12"},
		{MetricKey: "team_count", Value: "4"},
	}
	for _, c := range calibrations {
		database.Where("metric_key = ?", c.MetricKey).Assign(c).FirstOrCreate(&c)
	}

	log.Println("Successfully seeded ~30 records per table for all models!")
}
