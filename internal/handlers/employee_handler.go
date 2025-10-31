package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"github.com/tvolodi/ai-bpms-hr-service/internal/models"
	"github.com/tvolodi/ai-bpms-hr-service/internal/services"
)

// EmployeeHandler handles HTTP requests for employee management
type EmployeeHandler struct {
	service *services.EmployeeService
	logger  *logrus.Logger
}

// NewEmployeeHandler creates a new employee handler
func NewEmployeeHandler(service *services.EmployeeService, logger *logrus.Logger) *EmployeeHandler {
	return &EmployeeHandler{
		service: service,
		logger:  logger,
	}
}

// RegisterRoutes registers all employee routes
func (h *EmployeeHandler) RegisterRoutes(router *gin.RouterGroup) {
	router.POST("/employees", h.CreateEmployee)
	router.GET("/employees", h.ListEmployees)
	router.GET("/employees/:id", h.GetEmployee)
	router.PUT("/employees/:id", h.UpdateEmployee)
	router.DELETE("/employees/:id", h.TerminateEmployee)
	router.GET("/employees/department/:departmentId", h.ListEmployeesByDepartment)
	router.GET("/employees/manager/:managerId", h.ListEmployeesByManager)
	router.GET("/employees/status/:status", h.ListEmployeesByStatus)
}

// CreateEmployee creates a new employee
// @Summary Create a new employee
// @Description Create a new employee record
// @Tags employees
// @Accept  json
// @Produce  json
// @Param employee body models.Employee true "Employee data"
// @Success 201 {object} models.Employee
// @Failure 400 {object} ErrorResponse
// @Router /employees [post]
func (h *EmployeeHandler) CreateEmployee(c *gin.Context) {
	var employee models.Employee

	if err := c.ShouldBindJSON(&employee); err != nil {
		h.logger.WithError(err).Warn("Invalid request body")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if err := h.service.CreateEmployee(&employee); err != nil {
		h.logger.WithError(err).Error("Failed to create employee")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, employee)
}

// GetEmployee retrieves an employee by ID
// @Summary Get employee by ID
// @Description Retrieve employee details
// @Tags employees
// @Produce  json
// @Param id path string true "Employee ID"
// @Success 200 {object} models.Employee
// @Failure 404 {object} ErrorResponse
// @Router /employees/{id} [get]
func (h *EmployeeHandler) GetEmployee(c *gin.Context) {
	id := c.Param("id")

	employee, err := h.service.GetEmployee(id)
	if err != nil {
		h.logger.WithError(err).Warn("Employee not found")
		c.JSON(http.StatusNotFound, gin.H{"error": "Employee not found"})
		return
	}

	c.JSON(http.StatusOK, employee)
}

// ListEmployees lists all employees
// @Summary List all employees
// @Description List employees with pagination
// @Tags employees
// @Produce  json
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(20)
// @Success 200 {array} models.Employee
// @Router /employees [get]
func (h *EmployeeHandler) ListEmployees(c *gin.Context) {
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

	employees, total, err := h.service.ListEmployees(page, pageSize)
	if err != nil {
		h.logger.WithError(err).Error("Failed to list employees")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       employees,
		"total":      total,
		"page":       page,
		"pageSize":   pageSize,
		"totalPages": (total + int64(pageSize) - 1) / int64(pageSize),
	})
}

// UpdateEmployee updates an employee
// @Summary Update employee
// @Description Update employee information
// @Tags employees
// @Accept  json
// @Produce  json
// @Param id path string true "Employee ID"
// @Param employee body models.Employee true "Updated employee data"
// @Success 200 {object} models.Employee
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /employees/{id} [put]
func (h *EmployeeHandler) UpdateEmployee(c *gin.Context) {
	id := c.Param("id")

	var employee models.Employee
	if err := c.ShouldBindJSON(&employee); err != nil {
		h.logger.WithError(err).Warn("Invalid request body")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	employee.ID = id

	if err := h.service.UpdateEmployee(&employee); err != nil {
		h.logger.WithError(err).Error("Failed to update employee")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, employee)
}

// TerminateEmployee terminates an employee
// @Summary Terminate employee
// @Description Mark employee as terminated
// @Tags employees
// @Param id path string true "Employee ID"
// @Success 200 {object} gin.H
// @Failure 404 {object} ErrorResponse
// @Router /employees/{id} [delete]
func (h *EmployeeHandler) TerminateEmployee(c *gin.Context) {
	id := c.Param("id")

	if err := h.service.TerminateEmployee(id); err != nil {
		h.logger.WithError(err).Error("Failed to terminate employee")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Employee terminated successfully"})
}

// ListEmployeesByDepartment lists employees in a department
// @Summary List employees by department
// @Description List employees in a specific department
// @Tags employees
// @Produce  json
// @Param departmentId path string true "Department ID"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(20)
// @Success 200 {array} models.Employee
// @Router /employees/department/{departmentId} [get]
func (h *EmployeeHandler) ListEmployeesByDepartment(c *gin.Context) {
	departmentID := c.Param("departmentId")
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

	employees, total, err := h.service.ListEmployeesByDepartment(departmentID, page, pageSize)
	if err != nil {
		h.logger.WithError(err).Error("Failed to list employees")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       employees,
		"total":      total,
		"page":       page,
		"pageSize":   pageSize,
		"totalPages": (total + int64(pageSize) - 1) / int64(pageSize),
	})
}

// ListEmployeesByManager lists employees under a manager
// @Summary List employees by manager
// @Description List employees managed by a specific manager
// @Tags employees
// @Produce  json
// @Param managerId path string true "Manager ID"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(20)
// @Success 200 {array} models.Employee
// @Router /employees/manager/{managerId} [get]
func (h *EmployeeHandler) ListEmployeesByManager(c *gin.Context) {
	managerID := c.Param("managerId")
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

	employees, total, err := h.service.ListEmployeesByManager(managerID, page, pageSize)
	if err != nil {
		h.logger.WithError(err).Error("Failed to list employees")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       employees,
		"total":      total,
		"page":       page,
		"pageSize":   pageSize,
		"totalPages": (total + int64(pageSize) - 1) / int64(pageSize),
	})
}

// ListEmployeesByStatus lists employees by employment status
// @Summary List employees by status
// @Description List employees with a specific employment status
// @Tags employees
// @Produce  json
// @Param status path string true "Employment status"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(20)
// @Success 200 {array} models.Employee
// @Router /employees/status/{status} [get]
func (h *EmployeeHandler) ListEmployeesByStatus(c *gin.Context) {
	status := c.Param("status")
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

	employees, total, err := h.service.GetEmployeesByStatus(status, page, pageSize)
	if err != nil {
		h.logger.WithError(err).Error("Failed to list employees")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       employees,
		"total":      total,
		"page":       page,
		"pageSize":   pageSize,
		"totalPages": (total + int64(pageSize) - 1) / int64(pageSize),
	})
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}
