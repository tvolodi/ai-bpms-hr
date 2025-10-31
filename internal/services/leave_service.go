package services

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/tvolodi/ai-bpms-hr-service/internal/models"
	"github.com/tvolodi/ai-bpms-hr-service/internal/repositories"
)

// LeaveService handles business logic for leave management
type LeaveService struct {
	leaveRepo    *repositories.LeaveRepository
	employeeRepo *repositories.EmployeeRepository
}

// NewLeaveService creates a new leave service
func NewLeaveService(leaveRepo *repositories.LeaveRepository, employeeRepo *repositories.EmployeeRepository) *LeaveService {
	return &LeaveService{
		leaveRepo:    leaveRepo,
		employeeRepo: employeeRepo,
	}
}

// CreateLeaveRequest creates a new leave request
func (s *LeaveService) CreateLeaveRequest(request *models.LeaveRequest) error {
	// Validate request
	if err := validateLeaveRequest(request); err != nil {
		return err
	}

	// Verify employee exists
	if _, err := s.employeeRepo.GetByID(request.EmployeeID); err != nil {
		return fmt.Errorf("employee not found: %w", err)
	}

	// Verify leave type exists
	if _, err := s.leaveRepo.GetLeaveType(request.LeaveTypeID); err != nil {
		return fmt.Errorf("leave type not found: %w", err)
	}

	// Generate ID if not provided
	if request.ID == "" {
		request.ID = uuid.New().String()
	}

	// Calculate number of days
	request.NumberOfDays = int(request.EndDate.Sub(request.StartDate).Hours() / 24)

	// Set default status
	if request.Status == "" {
		request.Status = "pending"
	}

	return s.leaveRepo.CreateLeaveRequest(request)
}

// GetLeaveRequest retrieves a leave request
func (s *LeaveService) GetLeaveRequest(id string) (*models.LeaveRequest, error) {
	if id == "" {
		return nil, fmt.Errorf("leave request ID cannot be empty")
	}
	return s.leaveRepo.GetLeaveRequest(id)
}

// ListEmployeeLeaveRequests lists leave requests for an employee
func (s *LeaveService) ListEmployeeLeaveRequests(employeeID string, page int, pageSize int) ([]models.LeaveRequest, int64, error) {
	if employeeID == "" {
		return nil, 0, fmt.Errorf("employee ID cannot be empty")
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize
	return s.leaveRepo.GetEmployeeLeaveRequests(employeeID, offset, pageSize)
}

// ListPendingLeaveRequests lists all pending leave requests
func (s *LeaveService) ListPendingLeaveRequests(page int, pageSize int) ([]models.LeaveRequest, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize
	return s.leaveRepo.GetPendingLeaveRequests(offset, pageSize)
}

// ApproveLeaveRequest approves a leave request
func (s *LeaveService) ApproveLeaveRequest(id string, approverID string, comments string) error {
	if id == "" {
		return fmt.Errorf("leave request ID cannot be empty")
	}

	request, err := s.leaveRepo.GetLeaveRequest(id)
	if err != nil {
		return err
	}

	if request.Status != "pending" {
		return fmt.Errorf("cannot approve non-pending request (current status: %s)", request.Status)
	}

	request.Status = "approved"
	request.ApprovedBy = approverID
	request.ApprovedDate = time.Now()
	request.Comments = comments

	return s.leaveRepo.UpdateLeaveRequest(request)
}

// RejectLeaveRequest rejects a leave request
func (s *LeaveService) RejectLeaveRequest(id string, rejectorID string, comments string) error {
	if id == "" {
		return fmt.Errorf("leave request ID cannot be empty")
	}

	request, err := s.leaveRepo.GetLeaveRequest(id)
	if err != nil {
		return err
	}

	if request.Status != "pending" {
		return fmt.Errorf("cannot reject non-pending request (current status: %s)", request.Status)
	}

	request.Status = "rejected"
	request.ApprovedBy = rejectorID
	request.ApprovedDate = time.Now()
	request.Comments = comments

	return s.leaveRepo.UpdateLeaveRequest(request)
}

// GetLeaveBalance retrieves leave balance for an employee
func (s *LeaveService) GetLeaveBalance(employeeID string, leaveTypeID string) (*models.LeaveBalance, error) {
	if employeeID == "" {
		return nil, fmt.Errorf("employee ID cannot be empty")
	}
	if leaveTypeID == "" {
		return nil, fmt.Errorf("leave type ID cannot be empty")
	}

	// Verify employee exists
	if _, err := s.employeeRepo.GetByID(employeeID); err != nil {
		return nil, fmt.Errorf("employee not found: %w", err)
	}

	// Verify leave type exists
	if _, err := s.leaveRepo.GetLeaveType(leaveTypeID); err != nil {
		return nil, fmt.Errorf("leave type not found: %w", err)
	}

	return s.leaveRepo.GetLeaveBalance(employeeID, leaveTypeID)
}

// ListEmployeeLeaveBalances lists all leave balances for an employee
func (s *LeaveService) ListEmployeeLeaveBalances(employeeID string) ([]models.LeaveBalance, error) {
	if employeeID == "" {
		return nil, fmt.Errorf("employee ID cannot be empty")
	}

	// Verify employee exists
	if _, err := s.employeeRepo.GetByID(employeeID); err != nil {
		return nil, fmt.Errorf("employee not found: %w", err)
	}

	return s.leaveRepo.GetEmployeeAllLeaveBalances(employeeID)
}

// InitializeLeaveBalanceForEmployee initializes leave balance for a new employee
func (s *LeaveService) InitializeLeaveBalanceForEmployee(employeeID string) error {
	if employeeID == "" {
		return fmt.Errorf("employee ID cannot be empty")
	}

	// Verify employee exists
	if _, err := s.employeeRepo.GetByID(employeeID); err != nil {
		return fmt.Errorf("employee not found: %w", err)
	}

	leaveTypes, err := s.leaveRepo.GetAllLeaveTypes()
	if err != nil {
		return fmt.Errorf("failed to get leave types: %w", err)
	}

	currentYear := time.Now().Year()

	for _, leaveType := range leaveTypes {
		balance := &models.LeaveBalance{
			ID:             uuid.New().String(),
			EmployeeID:     employeeID,
			LeaveTypeID:    leaveType.ID,
			TotalAvailable: leaveType.AnnualQuota,
			Used:           0,
			Pending:        0,
			CarriedOver:    0,
			Year:           currentYear,
		}

		if err := s.leaveRepo.CreateOrUpdateLeaveBalance(balance); err != nil {
			return fmt.Errorf("failed to initialize leave balance: %w", err)
		}
	}

	return nil
}

// ListLeaveTypes lists all leave types
func (s *LeaveService) ListLeaveTypes() ([]models.LeaveType, error) {
	return s.leaveRepo.GetAllLeaveTypes()
}

// validateLeaveRequest validates leave request data
func validateLeaveRequest(req *models.LeaveRequest) error {
	if req.EmployeeID == "" {
		return fmt.Errorf("employee ID is required")
	}
	if req.LeaveTypeID == "" {
		return fmt.Errorf("leave type ID is required")
	}
	if req.StartDate.IsZero() {
		return fmt.Errorf("start date is required")
	}
	if req.EndDate.IsZero() {
		return fmt.Errorf("end date is required")
	}
	if req.EndDate.Before(req.StartDate) {
		return fmt.Errorf("end date cannot be before start date")
	}
	if req.Reason == "" {
		return fmt.Errorf("reason is required")
	}

	return nil
}
