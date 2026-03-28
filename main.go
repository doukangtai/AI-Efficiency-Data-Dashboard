package main

import (
	"log"

	"AI-Efficiency-Data-Dashboard/db"
	"AI-Efficiency-Data-Dashboard/handlers"
	"AI-Efficiency-Data-Dashboard/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize database
	database := db.InitDB()
	if database == nil {
		log.Fatal("Could not connect to PostgreSQL. Please ensure the database 'ai_dashboard' exists and the credentials are correct.")
	}

	// Initialize handlers
	authHandler := &handlers.AuthHandler{DB: database}
	dashHandler := &handlers.DashboardHandler{DB: database}
	adminHandler := &handlers.AdminHandler{DB: database}

	r := gin.Default()

	// CORS middleware (Internal development)
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Public Routes
	api := r.Group("/api/v1")
	{
		api.POST("/login", authHandler.Login)
		api.GET("/dashboard", dashHandler.GetDashboardStats)
		api.POST("/metrics/deploy", dashHandler.ReportDeployment)
	}

	// Protected Admin Routes
	admin := api.Group("/admin")
	admin.Use(middleware.AuthMiddleware())
	{
		admin.POST("/upload-efficiency", adminHandler.UploadEfficiency)
		admin.POST("/calibrate", adminHandler.CalibrateMetric)
	}

	// Serve Static Frontend (Optional, usually handled by Nginx)
	// r.Static("/", "./frontend/dist")

	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to run server: ", err)
	}
}
