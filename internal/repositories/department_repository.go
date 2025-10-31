package repositories

import (
	"errors"
	"fmt"

	"github.com/tvolodi/ai-bpms-hr-service/internal/models"
	"gorm.io/gorm"
)

// DepartmentRepository handles database operations for departments
type DepartmentRepository struct {
	db *gorm.DB
}

// NewDepartmentRepository creates a new department repository
func NewDepartmentRepository(db *gorm.DB) *DepartmentRepository {
	return &DepartmentRepository{db: db}
}

// Create inserts a new department
func (r *DepartmentRepository) Create(department *models.Department) error {
	if err := r.db.Create(department).Error; err != nil {
		return fmt.Errorf("failed to create department: %w", err)
	}
	return nil
}

// GetByID retrieves a department by ID
func (r *DepartmentRepository) GetByID(id string) (*models.Department, error) {
	var department models.Department
	if err := r.db.First(&department, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("department not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get department: %w", err)
	}
	return &department, nil
}

// GetAll retrieves all departments with optional pagination
func (r *DepartmentRepository) GetAll(offset int, limit int) ([]models.Department, int64, error) {
	var departments []models.Department
	var total int64

	// Count total records
	if err := r.db.Model(&models.Department{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count departments: %w", err)
	}

	// Fetch paginated records
	if err := r.db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&departments).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get departments: %w", err)
	}

	return departments, total, nil
}

// GetByParent retrieves all child departments of a parent
func (r *DepartmentRepository) GetByParent(parentID string) ([]models.Department, error) {
	var departments []models.Department
	if err := r.db.Where("parent_id = ?", parentID).Order("created_at DESC").Find(&departments).Error; err != nil {
		return nil, fmt.Errorf("failed to get child departments: %w", err)
	}
	return departments, nil
}

// GetByName retrieves a department by name
func (r *DepartmentRepository) GetByName(name string) (*models.Department, error) {
	var department models.Department
	if err := r.db.Where("name = ?", name).First(&department).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("department not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get department: %w", err)
	}
	return &department, nil
}

// Update updates an existing department
func (r *DepartmentRepository) Update(department *models.Department) error {
	if err := r.db.Save(department).Error; err != nil {
		return fmt.Errorf("failed to update department: %w", err)
	}
	return nil
}

// Delete deletes a department
func (r *DepartmentRepository) Delete(id string) error {
	// Check if department has employees or child departments
	var count int64

	// Check for employees
	if err := r.db.Model(&models.Employee{}).Where("department_id = ?", id).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check employees: %w", err)
	}

	if count > 0 {
		return fmt.Errorf("cannot delete department with existing employees")
	}

	// Check for child departments
	if err := r.db.Model(&models.Department{}).Where("parent_id = ?", id).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check child departments: %w", err)
	}

	if count > 0 {
		return fmt.Errorf("cannot delete department with child departments")
	}

	if err := r.db.Delete(&models.Department{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("failed to delete department: %w", err)
	}

	return nil
}

// GetEmployeeCount returns the number of employees in a department
func (r *DepartmentRepository) GetEmployeeCount(id string) (int64, error) {
	var count int64
	if err := r.db.Model(&models.Employee{}).Where("department_id = ?", id).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to count employees: %w", err)
	}
	return count, nil
}
