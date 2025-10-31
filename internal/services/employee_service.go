package services

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/tvolodi/ai-bpms-hr-service/internal/models"
	"github.com/tvolodi/ai-bpms-hr-service/internal/repositories"
)

// EmployeeService handles business logic for employee management
type EmployeeService struct {
	employeeRepo   *repositories.EmployeeRepository
	departmentRepo *repositories.DepartmentRepository
}

// NewEmployeeService creates a new employee service
func NewEmployeeService(employeeRepo *repositories.EmployeeRepository, departmentRepo *repositories.DepartmentRepository) *EmployeeService {
	return &EmployeeService{
		employeeRepo:   employeeRepo,
		departmentRepo: departmentRepo,
	}
}

// CreateEmployee creates a new employee
func (s *EmployeeService) CreateEmployee(employee *models.Employee) error {
	// Validate employee data
	if err := validateEmployee(employee); err != nil {
		return err
	}

	// Generate ID if not provided
	if employee.ID == "" {
		employee.ID = uuid.New().String()
	}

	// Verify department exists if provided
	if employee.DepartmentID != "" {
		if _, err := s.departmentRepo.GetByID(employee.DepartmentID); err != nil {
			return fmt.Errorf("invalid department: %w", err)
		}
	}

	// Set default employment status if not provided
	if employee.EmploymentStatus == "" {
		employee.EmploymentStatus = "active"
	}

	return s.employeeRepo.Create(employee)
}

// GetEmployee retrieves an employee by ID
func (s *EmployeeService) GetEmployee(id string) (*models.Employee, error) {
	if id == "" {
		return nil, fmt.Errorf("employee ID cannot be empty")
	}
	return s.employeeRepo.GetByID(id)
}

// ListEmployees lists all employees with pagination
func (s *EmployeeService) ListEmployees(page int, pageSize int) ([]models.Employee, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize
	return s.employeeRepo.GetAll(offset, pageSize)
}

// ListEmployeesByDepartment lists employees in a department
func (s *EmployeeService) ListEmployeesByDepartment(departmentID string, page int, pageSize int) ([]models.Employee, int64, error) {
	if departmentID == "" {
		return nil, 0, fmt.Errorf("department ID cannot be empty")
	}

	// Verify department exists
	if _, err := s.departmentRepo.GetByID(departmentID); err != nil {
		return nil, 0, fmt.Errorf("invalid department: %w", err)
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize
	return s.employeeRepo.GetByDepartment(departmentID, offset, pageSize)
}

// ListEmployeesByManager lists employees under a manager
func (s *EmployeeService) ListEmployeesByManager(managerID string, page int, pageSize int) ([]models.Employee, int64, error) {
	if managerID == "" {
		return nil, 0, fmt.Errorf("manager ID cannot be empty")
	}

	// Verify manager exists
	if _, err := s.employeeRepo.GetByID(managerID); err != nil {
		return nil, 0, fmt.Errorf("invalid manager: %w", err)
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize
	return s.employeeRepo.GetByManager(managerID, offset, pageSize)
}

// UpdateEmployee updates an existing employee
func (s *EmployeeService) UpdateEmployee(employee *models.Employee) error {
	if employee.ID == "" {
		return fmt.Errorf("employee ID cannot be empty")
	}

	// Verify employee exists
	existing, err := s.employeeRepo.GetByID(employee.ID)
	if err != nil {
		return fmt.Errorf("employee not found: %w", err)
	}

	// Verify department if changed
	if employee.DepartmentID != "" && employee.DepartmentID != existing.DepartmentID {
		if _, err := s.departmentRepo.GetByID(employee.DepartmentID); err != nil {
			return fmt.Errorf("invalid department: %w", err)
		}
	}

	return s.employeeRepo.Update(employee)
}

// TerminateEmployee terminates an employee
func (s *EmployeeService) TerminateEmployee(id string) error {
	if id == "" {
		return fmt.Errorf("employee ID cannot be empty")
	}

	// Verify employee exists
	employee, err := s.employeeRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("employee not found: %w", err)
	}

	employee.EmploymentStatus = "terminated"
	return s.employeeRepo.Update(employee)
}

// GetEmployeesByStatus retrieves employees by employment status
func (s *EmployeeService) GetEmployeesByStatus(status string, page int, pageSize int) ([]models.Employee, int64, error) {
	validStatuses := map[string]bool{
		"active":     true,
		"inactive":   true,
		"on_leave":   true,
		"terminated": true,
	}

	if !validStatuses[status] {
		return nil, 0, fmt.Errorf("invalid employment status: %s", status)
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize
	return s.employeeRepo.GetByStatus(status, offset, pageSize)
}

// validateEmployee validates employee data
func validateEmployee(emp *models.Employee) error {
	if emp.FirstName == "" {
		return fmt.Errorf("first name is required")
	}
	if emp.LastName == "" {
		return fmt.Errorf("last name is required")
	}
	if emp.Email == "" {
		return fmt.Errorf("email is required")
	}
	if emp.Position == "" {
		return fmt.Errorf("position is required")
	}
	if emp.HireDate.IsZero() {
		return fmt.Errorf("hire date is required")
	}

	return nil
}
