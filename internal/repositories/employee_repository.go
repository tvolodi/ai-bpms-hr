package repositories

import (
	"errors"
	"fmt"
	"time"

	"github.com/tvolodi/ai-bpms-hr-service/internal/models"
	"gorm.io/gorm"
)

// EmployeeRepository handles database operations for employees
type EmployeeRepository struct {
	db *gorm.DB
}

// NewEmployeeRepository creates a new employee repository
func NewEmployeeRepository(db *gorm.DB) *EmployeeRepository {
	return &EmployeeRepository{db: db}
}

// Create inserts a new employee into the database
func (r *EmployeeRepository) Create(employee *models.Employee) error {
	if err := r.db.Create(employee).Error; err != nil {
		return fmt.Errorf("failed to create employee: %w", err)
	}
	return nil
}

// GetByID retrieves an employee by ID
func (r *EmployeeRepository) GetByID(id string) (*models.Employee, error) {
	var employee models.Employee
	if err := r.db.Preload("Department").First(&employee, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("employee not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get employee: %w", err)
	}
	return &employee, nil
}

// GetByEmail retrieves an employee by email
func (r *EmployeeRepository) GetByEmail(email string) (*models.Employee, error) {
	var employee models.Employee
	if err := r.db.Preload("Department").First(&employee, "email = ?", email).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("employee not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get employee: %w", err)
	}
	return &employee, nil
}

// GetAll retrieves all employees with pagination
func (r *EmployeeRepository) GetAll(offset int, limit int) ([]models.Employee, int64, error) {
	var employees []models.Employee
	var total int64

	// Count total records
	if err := r.db.Model(&models.Employee{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count employees: %w", err)
	}

	// Fetch paginated records
	if err := r.db.Preload("Department").
		Offset(offset).
		Limit(limit).
		Order("created_at DESC").
		Find(&employees).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get employees: %w", err)
	}

	return employees, total, nil
}

// GetByDepartment retrieves all employees in a department
func (r *EmployeeRepository) GetByDepartment(departmentID string, offset int, limit int) ([]models.Employee, int64, error) {
	var employees []models.Employee
	var total int64

	query := r.db.Where("department_id = ?", departmentID)

	// Count total records
	if err := query.Model(&models.Employee{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count employees: %w", err)
	}

	// Fetch paginated records
	if err := query.Preload("Department").
		Offset(offset).
		Limit(limit).
		Order("created_at DESC").
		Find(&employees).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get employees: %w", err)
	}

	return employees, total, nil
}

// GetByManager retrieves all employees under a manager
func (r *EmployeeRepository) GetByManager(managerID string, offset int, limit int) ([]models.Employee, int64, error) {
	var employees []models.Employee
	var total int64

	query := r.db.Where("manager_id = ?", managerID)

	// Count total records
	if err := query.Model(&models.Employee{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count employees: %w", err)
	}

	// Fetch paginated records
	if err := query.Preload("Department").
		Offset(offset).
		Limit(limit).
		Order("created_at DESC").
		Find(&employees).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get employees: %w", err)
	}

	return employees, total, nil
}

// Update updates an existing employee
func (r *EmployeeRepository) Update(employee *models.Employee) error {
	if err := r.db.Save(employee).Error; err != nil {
		return fmt.Errorf("failed to update employee: %w", err)
	}
	return nil
}

// Delete soft deletes an employee (sets employment_status to terminated)
func (r *EmployeeRepository) Delete(id string) error {
	if err := r.db.Model(&models.Employee{}).Where("id = ?", id).Update("employment_status", "terminated").Error; err != nil {
		return fmt.Errorf("failed to delete employee: %w", err)
	}
	return nil
}

// GetByStatus retrieves employees by employment status
func (r *EmployeeRepository) GetByStatus(status string, offset int, limit int) ([]models.Employee, int64, error) {
	var employees []models.Employee
	var total int64

	query := r.db.Where("employment_status = ?", status)

	// Count total records
	if err := query.Model(&models.Employee{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count employees: %w", err)
	}

	// Fetch paginated records
	if err := query.Preload("Department").
		Offset(offset).
		Limit(limit).
		Order("created_at DESC").
		Find(&employees).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get employees: %w", err)
	}

	return employees, total, nil
}

// GetUpcomingBirthdays retrieves employees with birthdays in the next N days
func (r *EmployeeRepository) GetUpcomingBirthdays(days int) ([]models.Employee, error) {
	var employees []models.Employee
	today := time.Now()
	endDate := today.AddDate(0, 0, days)

	// For simplicity, this checks month and day, ignoring year
	if err := r.db.
		Where("EXTRACT(MONTH FROM date_of_birth) = EXTRACT(MONTH FROM NOW()) OR EXTRACT(MONTH FROM date_of_birth) = EXTRACT(MONTH FROM NOW() + INTERVAL '1 day')").
		Where("EXTRACT(DAY FROM date_of_birth) >= EXTRACT(DAY FROM NOW()) AND EXTRACT(DAY FROM date_of_birth) <= ?", endDate.Day()).
		Preload("Department").
		Find(&employees).Error; err != nil {
		return nil, fmt.Errorf("failed to get upcoming birthdays: %w", err)
	}

	return employees, nil
}
