package repositories

import (
	"errors"
	"fmt"

	"github.com/tvolodi/ai-bpms-hr-service/internal/models"
	"gorm.io/gorm"
)

// LeaveRepository handles database operations for leave management
type LeaveRepository struct {
	db *gorm.DB
}

// NewLeaveRepository creates a new leave repository
func NewLeaveRepository(db *gorm.DB) *LeaveRepository {
	return &LeaveRepository{db: db}
}

// CreateLeaveRequest creates a new leave request
func (r *LeaveRepository) CreateLeaveRequest(request *models.LeaveRequest) error {
	if err := r.db.Create(request).Error; err != nil {
		return fmt.Errorf("failed to create leave request: %w", err)
	}
	return nil
}

// GetLeaveRequest retrieves a leave request by ID
func (r *LeaveRepository) GetLeaveRequest(id string) (*models.LeaveRequest, error) {
	var request models.LeaveRequest
	if err := r.db.Preload("Employee").Preload("LeaveType").First(&request, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("leave request not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get leave request: %w", err)
	}
	return &request, nil
}

// GetEmployeeLeaveRequests retrieves all leave requests for an employee
func (r *LeaveRepository) GetEmployeeLeaveRequests(employeeID string, offset int, limit int) ([]models.LeaveRequest, int64, error) {
	var requests []models.LeaveRequest
	var total int64

	query := r.db.Where("employee_id = ?", employeeID)

	// Count total
	if err := query.Model(&models.LeaveRequest{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count requests: %w", err)
	}

	// Fetch paginated
	if err := query.Preload("Employee").Preload("LeaveType").
		Offset(offset).Limit(limit).Order("created_at DESC").Find(&requests).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get leave requests: %w", err)
	}

	return requests, total, nil
}

// GetPendingLeaveRequests retrieves all pending leave requests
func (r *LeaveRepository) GetPendingLeaveRequests(offset int, limit int) ([]models.LeaveRequest, int64, error) {
	var requests []models.LeaveRequest
	var total int64

	query := r.db.Where("status = ?", "pending")

	// Count total
	if err := query.Model(&models.LeaveRequest{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count requests: %w", err)
	}

	// Fetch paginated
	if err := query.Preload("Employee").Preload("LeaveType").
		Offset(offset).Limit(limit).Order("created_at ASC").Find(&requests).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get leave requests: %w", err)
	}

	return requests, total, nil
}

// UpdateLeaveRequest updates a leave request
func (r *LeaveRepository) UpdateLeaveRequest(request *models.LeaveRequest) error {
	if err := r.db.Save(request).Error; err != nil {
		return fmt.Errorf("failed to update leave request: %w", err)
	}
	return nil
}

// GetLeaveBalance retrieves leave balance for an employee
func (r *LeaveRepository) GetLeaveBalance(employeeID string, leaveTypeID string) (*models.LeaveBalance, error) {
	var balance models.LeaveBalance
	if err := r.db.Where("employee_id = ? AND leave_type_id = ?", employeeID, leaveTypeID).
		Preload("Employee").Preload("LeaveType").First(&balance).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("leave balance not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get leave balance: %w", err)
	}
	return &balance, nil
}

// GetEmployeeAllLeaveBalances retrieves all leave balances for an employee
func (r *LeaveRepository) GetEmployeeAllLeaveBalances(employeeID string) ([]models.LeaveBalance, error) {
	var balances []models.LeaveBalance
	if err := r.db.Where("employee_id = ?", employeeID).
		Preload("Employee").Preload("LeaveType").Find(&balances).Error; err != nil {
		return nil, fmt.Errorf("failed to get leave balances: %w", err)
	}
	return balances, nil
}

// UpdateLeaveBalance updates leave balance
func (r *LeaveRepository) UpdateLeaveBalance(balance *models.LeaveBalance) error {
	if err := r.db.Save(balance).Error; err != nil {
		return fmt.Errorf("failed to update leave balance: %w", err)
	}
	return nil
}

// CreateOrUpdateLeaveBalance creates or updates leave balance
func (r *LeaveRepository) CreateOrUpdateLeaveBalance(balance *models.LeaveBalance) error {
	// Try to update first
	result := r.db.Model(&models.LeaveBalance{}).
		Where("employee_id = ? AND leave_type_id = ?", balance.EmployeeID, balance.LeaveTypeID).
		Updates(balance)

	// If no rows affected, create new record
	if result.RowsAffected == 0 {
		if err := r.db.Create(balance).Error; err != nil {
			return fmt.Errorf("failed to create leave balance: %w", err)
		}
	} else if result.Error != nil {
		return fmt.Errorf("failed to upsert leave balance: %w", result.Error)
	}

	return nil
}

// GetLeaveType retrieves a leave type by ID
func (r *LeaveRepository) GetLeaveType(id string) (*models.LeaveType, error) {
	var leaveType models.LeaveType
	if err := r.db.First(&leaveType, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("leave type not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get leave type: %w", err)
	}
	return &leaveType, nil
}

// GetAllLeaveTypes retrieves all leave types
func (r *LeaveRepository) GetAllLeaveTypes() ([]models.LeaveType, error) {
	var leaveTypes []models.LeaveType
	if err := r.db.Find(&leaveTypes).Error; err != nil {
		return nil, fmt.Errorf("failed to get leave types: %w", err)
	}
	return leaveTypes, nil
}
