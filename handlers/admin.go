package handlers

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"time"

	"AI-Efficiency-Data-Dashboard/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AdminHandler struct {
	DB *gorm.DB
}

// UploadEfficiency handles WeCom project efficiency data upload (CSV)
func (h *AdminHandler) UploadEfficiency(c *gin.Context) {
	if h.DB == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database not connected"})
		return
	}

	file, _, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read CSV"})
		return
	}

	// Skip header and process records
	for i, record := range records {
		if i == 0 || len(record) < 4 {
			continue // Skip header or empty rows
		}

		projectName := record[0]
		phase := record[1]
		aiDays, _ := strconv.ParseFloat(record[2], 64)
		tradDays, _ := strconv.ParseFloat(record[3], 64)

		efficiency := models.ProjectEfficiency{
			ProjectName: projectName,
			Phase:       phase,
			AIDays:      aiDays,
			TradDays:    tradDays,
			UpdatedAt:   time.Now(),
		}

		// Update if exists (Project + Phase), or create new
		h.DB.Where("project_name = ? AND phase = ?", projectName, phase).
			Assign(efficiency).
			FirstOrCreate(&efficiency)
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "count": len(records) - 1})
}

// CalibrateMetric manually overrides a dashboard metric
func (h *AdminHandler) CalibrateMetric(c *gin.Context) {
	var input struct {
		Key   string `json:"key" binding:"required"`
		Value string `json:"value" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	if h.DB == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database not connected"})
		return
	}

	calibration := models.Calibration{
		MetricKey: input.Key,
		Value:     input.Value,
		UpdatedAt: time.Now(),
	}

	h.DB.Where("metric_key = ?", input.Key).
		Assign(calibration).
		FirstOrCreate(&calibration)

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}
