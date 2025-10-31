package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"github.com/tvolodi/ai-bpms-hr-service/internal/models"
	"github.com/tvolodi/ai-bpms-hr-service/internal/services"
)

// SalaryHandler handles HTTP requests for salary and benefits management
type SalaryHandler struct {
	service *services.SalaryService
	logger  *logrus.Logger
}

// NewSalaryHandler creates a new salary handler
func NewSalaryHandler(service *services.SalaryService, logger *logrus.Logger) *SalaryHandler {
	return &SalaryHandler{
		service: service,
		logger:  logger,
	}
}

// RegisterRoutes registers all salary routes
func (h *SalaryHandler) RegisterRoutes(router *gin.RouterGroup) {
	router.POST("/salary-records", h.CreateSalaryRecord)
	router.GET("/salary-records/:id", h.GetSalaryRecord)
	router.GET("/salary-records/employee/:employeeId/current", h.GetCurrentSalary)
	router.GET("/salary-records/employee/:employeeId/history", h.ListSalaryHistory)
	router.PUT("/salary-records/:id", h.UpdateSalaryRecord)

	router.POST("/benefits", h.CreateBenefit)
	router.GET("/benefits/:id", h.GetBenefit)
	router.GET("/benefits/employee/:employeeId", h.ListEmployeeBenefits)
	router.PUT("/benefits/:id", h.UpdateBenefit)
	router.DELETE("/benefits/:id", h.ArchiveBenefit)
}

// CreateSalaryRecord creates a new salary record
// @Summary Create salary record
// @Description Create a new salary record for an employee
// @Tags salary
// @Accept  json
// @Produce  json
// @Param record body models.SalaryRecord true "Salary record data"
// @Success 201 {object} models.SalaryRecord
// @Failure 400 {object} ErrorResponse
// @Router /salary-records [post]
func (h *SalaryHandler) CreateSalaryRecord(c *gin.Context) {
	var record models.SalaryRecord

	if err := c.ShouldBindJSON(&record); err != nil {
		h.logger.WithError(err).Warn("Invalid request body")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if err := h.service.CreateSalaryRecord(&record); err != nil {
		h.logger.WithError(err).Error("Failed to create salary record")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, record)
}

// GetSalaryRecord retrieves a salary record
// @Summary Get salary record
// @Description Retrieve salary record details
// @Tags salary
// @Produce  json
// @Param id path string true "Salary Record ID"
// @Success 200 {object} models.SalaryRecord
// @Failure 404 {object} ErrorResponse
// @Router /salary-records/{id} [get]
func (h *SalaryHandler) GetSalaryRecord(c *gin.Context) {
	id := c.Param("id")

	record, err := h.service.GetSalaryRecord(id)
	if err != nil {
		h.logger.WithError(err).Warn("Salary record not found")
		c.JSON(http.StatusNotFound, gin.H{"error": "Salary record not found"})
		return
	}

	c.JSON(http.StatusOK, record)
}

// GetCurrentSalary retrieves current salary for an employee
// @Summary Get current salary
// @Description Get the current active salary for an employee
// @Tags salary
// @Produce  json
// @Param employeeId path string true "Employee ID"
// @Success 200 {object} models.SalaryRecord
// @Failure 404 {object} ErrorResponse
// @Router /salary-records/employee/{employeeId}/current [get]
func (h *SalaryHandler) GetCurrentSalary(c *gin.Context) {
	employeeID := c.Param("employeeId")

	record, err := h.service.GetCurrentSalary(employeeID)
	if err != nil {
		h.logger.WithError(err).Error("Failed to get current salary")
		c.JSON(http.StatusNotFound, gin.H{"error": "No active salary record found"})
		return
	}

	c.JSON(http.StatusOK, record)
}

// ListSalaryHistory lists salary history for an employee
// @Summary List salary history
// @Description Get salary history for an employee
// @Tags salary
// @Produce  json
// @Param employeeId path string true "Employee ID"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(20)
// @Success 200 {array} models.SalaryRecord
// @Router /salary-records/employee/{employeeId}/history [get]
func (h *SalaryHandler) ListSalaryHistory(c *gin.Context) {
	employeeID := c.Param("employeeId")
	page := 1
	pageSize := 20

	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil {
			page = parsed
		}
	}

	if ps := c.Query("pageSize"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil && parsed <= 100 {
			pageSize = parsed
		}
	}

	records, total, err := h.service.ListSalaryHistory(employeeID, page, pageSize)
	if err != nil {
		h.logger.WithError(err).Error("Failed to list salary history")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       records,
		"total":      total,
		"page":       page,
		"pageSize":   pageSize,
		"totalPages": (total + int64(pageSize) - 1) / int64(pageSize),
	})
}

// UpdateSalaryRecord updates a salary record
// @Summary Update salary record
// @Description Update salary record information
// @Tags salary
// @Accept  json
// @Produce  json
// @Param id path string true "Salary Record ID"
// @Param record body models.SalaryRecord true "Updated salary record data"
// @Success 200 {object} models.SalaryRecord
// @Failure 400 {object} ErrorResponse
// @Router /salary-records/{id} [put]
func (h *SalaryHandler) UpdateSalaryRecord(c *gin.Context) {
	id := c.Param("id")

	var record models.SalaryRecord
	if err := c.ShouldBindJSON(&record); err != nil {
		h.logger.WithError(err).Warn("Invalid request body")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	record.ID = id

	if err := h.service.UpdateSalaryRecord(&record); err != nil {
		h.logger.WithError(err).Error("Failed to update salary record")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, record)
}

// CreateBenefit creates a new benefit record
// @Summary Create benefit
// @Description Create a new benefit record
// @Tags benefits
// @Accept  json
// @Produce  json
// @Param benefit body models.Benefit true "Benefit data"
// @Success 201 {object} models.Benefit
// @Failure 400 {object} ErrorResponse
// @Router /benefits [post]
func (h *SalaryHandler) CreateBenefit(c *gin.Context) {
	var benefit models.Benefit

	if err := c.ShouldBindJSON(&benefit); err != nil {
		h.logger.WithError(err).Warn("Invalid request body")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if err := h.service.CreateBenefit(&benefit); err != nil {
		h.logger.WithError(err).Error("Failed to create benefit")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, benefit)
}

// GetBenefit retrieves a benefit
// @Summary Get benefit
// @Description Retrieve benefit details
// @Tags benefits
// @Produce  json
// @Param id path string true "Benefit ID"
// @Success 200 {object} models.Benefit
// @Failure 404 {object} ErrorResponse
// @Router /benefits/{id} [get]
func (h *SalaryHandler) GetBenefit(c *gin.Context) {
	id := c.Param("id")

	benefit, err := h.service.GetBenefit(id)
	if err != nil {
		h.logger.WithError(err).Warn("Benefit not found")
		c.JSON(http.StatusNotFound, gin.H{"error": "Benefit not found"})
		return
	}

	c.JSON(http.StatusOK, benefit)
}

// ListEmployeeBenefits lists benefits for an employee
// @Summary List employee benefits
// @Description List all active benefits for an employee
// @Tags benefits
// @Produce  json
// @Param employeeId path string true "Employee ID"
// @Success 200 {array} models.Benefit
// @Router /benefits/employee/{employeeId} [get]
func (h *SalaryHandler) ListEmployeeBenefits(c *gin.Context) {
	employeeID := c.Param("employeeId")

	benefits, err := h.service.ListEmployeeBenefits(employeeID)
	if err != nil {
		h.logger.WithError(err).Error("Failed to list benefits")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, benefits)
}

// UpdateBenefit updates a benefit record
// @Summary Update benefit
// @Description Update benefit information
// @Tags benefits
// @Accept  json
// @Produce  json
// @Param id path string true "Benefit ID"
// @Param benefit body models.Benefit true "Updated benefit data"
// @Success 200 {object} models.Benefit
// @Failure 400 {object} ErrorResponse
// @Router /benefits/{id} [put]
func (h *SalaryHandler) UpdateBenefit(c *gin.Context) {
	id := c.Param("id")

	var benefit models.Benefit
	if err := c.ShouldBindJSON(&benefit); err != nil {
		h.logger.WithError(err).Warn("Invalid request body")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	benefit.ID = id

	if err := h.service.UpdateBenefit(&benefit); err != nil {
		h.logger.WithError(err).Error("Failed to update benefit")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, benefit)
}

// ArchiveBenefit archives a benefit record
// @Summary Archive benefit
// @Description Archive (end) a benefit record
// @Tags benefits
// @Param id path string true "Benefit ID"
// @Success 200 {object} gin.H
// @Router /benefits/{id} [delete]
func (h *SalaryHandler) ArchiveBenefit(c *gin.Context) {
	id := c.Param("id")

	if err := h.service.ArchiveBenefit(id); err != nil {
		h.logger.WithError(err).Error("Failed to archive benefit")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Benefit archived successfully"})
}
