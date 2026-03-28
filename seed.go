package main

import (
	"log"
	"time"

	"AI-Efficiency-Data-Dashboard/db"
	"AI-Efficiency-Data-Dashboard/models"
)

func main() {
	database := db.InitDB()

	// 1. Seed Token Ranking
	users := []models.TokenUsage{
		{UserName: "Alex Chen", TeamName: "前端团队", DailyUsage: 350000, TotalUsage: 1200000},
		{UserName: "Jame Tooing", TeamName: "后端团队", DailyUsage: 100000, TotalUsage: 800000},
		{UserName: "Bulen Lixe", TeamName: "AI 实验室", DailyUsage: 70000, TotalUsage: 250000},
		{UserName: "Brovn Karher", TeamName: "运维团队", DailyUsage: 40000, TotalUsage: 150000},
	}
	for _, u := range users {
		database.Create(&u)
	}

	// 2. Seed PR Silicon
	database.Create(&models.PRSiliconMetric{
		AILines:    3800,
		HumanLines: 6200,
		Date:       time.Now(),
	})

	// 3. Seed Efficiency
	projects := []models.ProjectEfficiency{
		{ProjectName: "凤凰项目", Phase: "需求", AIDays: 1.5, TradDays: 2.2},
		{ProjectName: "凤凰项目", Phase: "设计", AIDays: 2.1, TradDays: 3.5},
		{ProjectName: "凤凰项目", Phase: "编码", AIDays: 3.2, TradDays: 5.8},
		{ProjectName: "凤凰项目", Phase: "测试", AIDays: 1.8, TradDays: 3.1},
		{ProjectName: "凤凰项目", Phase: "端到端", AIDays: 4.5, TradDays: 7.2},
		
		{ProjectName: "雷霆系统", Phase: "需求", AIDays: 2.0, TradDays: 2.8},
		{ProjectName: "雷霆系统", Phase: "编码", AIDays: 4.5, TradDays: 8.5},
	}
	for _, p := range projects {
		database.Create(&p)
	}

	// 4. Seed Team Usage
	teams := []models.TeamUsageStats{
		{TeamName: "前端团队", AIUserCount: 15, NonAIUserCount: 5, Date: time.Now()},
		{TeamName: "后端团队", AIUserCount: 22, NonAIUserCount: 8, Date: time.Now()},
		{TeamName: "AI 实验室", AIUserCount: 10, NonAIUserCount: 0, Date: time.Now()},
		{TeamName: "运维团队", AIUserCount: 5, NonAIUserCount: 12, Date: time.Now()},
	}
	for _, t := range teams {
		database.Create(&t)
	}

	log.Println("Sample data seeded successfully!")
}
