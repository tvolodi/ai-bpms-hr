package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"github.com/tvolodi/ai-bpms-hr-service/internal/models"
	"github.com/tvolodi/ai-bpms-hr-service/internal/services"
)

// LeaveHandler handles HTTP requests for leave management
type LeaveHandler struct {
	service *services.LeaveService
	logger  *logrus.Logger
}

// NewLeaveHandler creates a new leave handler
func NewLeaveHandler(service *services.LeaveService, logger *logrus.Logger) *LeaveHandler {
	return &LeaveHandler{
		service: service,
		logger:  logger,
	}
}

// RegisterRoutes registers all leave routes
func (h *LeaveHandler) RegisterRoutes(router *gin.RouterGroup) {
	router.POST("/leave-requests", h.CreateLeaveRequest)
	router.GET("/leave-requests/:id", h.GetLeaveRequest)
	router.GET("/leave-requests/employee/:employeeId", h.ListEmployeeLeaveRequests)
	router.GET("/leave-requests/pending", h.ListPendingLeaveRequests)
	router.PUT("/leave-requests/:id/approve", h.ApproveLeaveRequest)
	router.PUT("/leave-requests/:id/reject", h.RejectLeaveRequest)
	router.GET("/leave-balance/:employeeId/:leaveTypeId", h.GetLeaveBalance)
	router.GET("/leave-balance/employee/:employeeId", h.ListEmployeeLeaveBalances)
	router.GET("/leave-types", h.ListLeaveTypes)
}

// CreateLeaveRequest creates a new leave request
// @Summary Create leave request
// @Description Create a new leave request
// @Tags leave
// @Accept  json
// @Produce  json
// @Param request body models.LeaveRequest true "Leave request data"
// @Success 201 {object} models.LeaveRequest
// @Failure 400 {object} ErrorResponse
// @Router /leave-requests [post]
func (h *LeaveHandler) CreateLeaveRequest(c *gin.Context) {
	var request models.LeaveRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		h.logger.WithError(err).Warn("Invalid request body")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if err := h.service.CreateLeaveRequest(&request); err != nil {
		h.logger.WithError(err).Error("Failed to create leave request")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, request)
}

// GetLeaveRequest retrieves a leave request
// @Summary Get leave request
// @Description Retrieve leave request details
// @Tags leave
// @Produce  json
// @Param id path string true "Leave Request ID"
// @Success 200 {object} models.LeaveRequest
// @Failure 404 {object} ErrorResponse
// @Router /leave-requests/{id} [get]
func (h *LeaveHandler) GetLeaveRequest(c *gin.Context) {
	id := c.Param("id")

	request, err := h.service.GetLeaveRequest(id)
	if err != nil {
		h.logger.WithError(err).Warn("Leave request not found")
		c.JSON(http.StatusNotFound, gin.H{"error": "Leave request not found"})
		return
	}

	c.JSON(http.StatusOK, request)
}

// ListEmployeeLeaveRequests lists leave requests for an employee
// @Summary List employee leave requests
// @Description List leave requests for a specific employee
// @Tags leave
// @Produce  json
// @Param employeeId path string true "Employee ID"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(20)
// @Success 200 {array} models.LeaveRequest
// @Router /leave-requests/employee/{employeeId} [get]
func (h *LeaveHandler) ListEmployeeLeaveRequests(c *gin.Context) {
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

	requests, total, err := h.service.ListEmployeeLeaveRequests(employeeID, page, pageSize)
	if err != nil {
		h.logger.WithError(err).Error("Failed to list leave requests")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       requests,
		"total":      total,
		"page":       page,
		"pageSize":   pageSize,
		"totalPages": (total + int64(pageSize) - 1) / int64(pageSize),
	})
}

// ListPendingLeaveRequests lists all pending leave requests
// @Summary List pending leave requests
// @Description List all pending leave requests for approval
// @Tags leave
// @Produce  json
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(20)
// @Success 200 {array} models.LeaveRequest
// @Router /leave-requests/pending [get]
func (h *LeaveHandler) ListPendingLeaveRequests(c *gin.Context) {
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

	requests, total, err := h.service.ListPendingLeaveRequests(page, pageSize)
	if err != nil {
		h.logger.WithError(err).Error("Failed to list pending requests")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       requests,
		"total":      total,
		"page":       page,
		"pageSize":   pageSize,
		"totalPages": (total + int64(pageSize) - 1) / int64(pageSize),
	})
}

// ApproveLeaveRequest approves a leave request
// @Summary Approve leave request
// @Description Approve a pending leave request
// @Tags leave
// @Accept  json
// @Produce  json
// @Param id path string true "Leave Request ID"
// @Param approval body ApprovalRequest true "Approval data"
// @Success 200 {object} gin.H
// @Failure 400 {object} ErrorResponse
// @Router /leave-requests/{id}/approve [put]
func (h *LeaveHandler) ApproveLeaveRequest(c *gin.Context) {
	id := c.Param("id")

	var approval ApprovalRequest
	if err := c.ShouldBindJSON(&approval); err != nil {
		h.logger.WithError(err).Warn("Invalid request body")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if err := h.service.ApproveLeaveRequest(id, approval.ApprovedBy, approval.Comments); err != nil {
		h.logger.WithError(err).Error("Failed to approve leave request")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Leave request approved successfully"})
}

// RejectLeaveRequest rejects a leave request
// @Summary Reject leave request
// @Description Reject a pending leave request
// @Tags leave
// @Accept  json
// @Produce  json
// @Param id path string true "Leave Request ID"
// @Param rejection body RejectionRequest true "Rejection data"
// @Success 200 {object} gin.H
// @Failure 400 {object} ErrorResponse
// @Router /leave-requests/{id}/reject [put]
func (h *LeaveHandler) RejectLeaveRequest(c *gin.Context) {
	id := c.Param("id")

	var rejection RejectionRequest
	if err := c.ShouldBindJSON(&rejection); err != nil {
		h.logger.WithError(err).Warn("Invalid request body")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if err := h.service.RejectLeaveRequest(id, rejection.RejectedBy, rejection.Comments); err != nil {
		h.logger.WithError(err).Error("Failed to reject leave request")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Leave request rejected successfully"})
}

// GetLeaveBalance retrieves leave balance for an employee
// @Summary Get leave balance
// @Description Get leave balance for a specific leave type
// @Tags leave
// @Produce  json
// @Param employeeId path string true "Employee ID"
// @Param leaveTypeId path string true "Leave Type ID"
// @Success 200 {object} models.LeaveBalance
// @Failure 404 {object} ErrorResponse
// @Router /leave-balance/{employeeId}/{leaveTypeId} [get]
func (h *LeaveHandler) GetLeaveBalance(c *gin.Context) {
	employeeID := c.Param("employeeId")
	leaveTypeID := c.Param("leaveTypeId")

	balance, err := h.service.GetLeaveBalance(employeeID, leaveTypeID)
	if err != nil {
		h.logger.WithError(err).Error("Failed to get leave balance")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, balance)
}

// ListEmployeeLeaveBalances lists all leave balances for an employee
// @Summary List employee leave balances
// @Description List all leave balances for a specific employee
// @Tags leave
// @Produce  json
// @Param employeeId path string true "Employee ID"
// @Success 200 {array} models.LeaveBalance
// @Router /leave-balance/employee/{employeeId} [get]
func (h *LeaveHandler) ListEmployeeLeaveBalances(c *gin.Context) {
	employeeID := c.Param("employeeId")

	balances, err := h.service.ListEmployeeLeaveBalances(employeeID)
	if err != nil {
		h.logger.WithError(err).Error("Failed to list leave balances")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, balances)
}

// ListLeaveTypes lists all leave types
// @Summary List leave types
// @Description List all available leave types
// @Tags leave
// @Produce  json
// @Success 200 {array} models.LeaveType
// @Router /leave-types [get]
func (h *LeaveHandler) ListLeaveTypes(c *gin.Context) {
	leaveTypes, err := h.service.ListLeaveTypes()
	if err != nil {
		h.logger.WithError(err).Error("Failed to list leave types")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, leaveTypes)
}

// ApprovalRequest represents a leave approval request
type ApprovalRequest struct {
	ApprovedBy string `json:"approved_by" binding:"required"`
	Comments   string `json:"comments"`
}

// RejectionRequest represents a leave rejection request
type RejectionRequest struct {
	RejectedBy string `json:"rejected_by" binding:"required"`
	Comments   string `json:"comments"`
}
