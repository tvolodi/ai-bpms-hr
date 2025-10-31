package repositories

import (
	"errors"
	"fmt"
	"time"

	"github.com/tvolodi/ai-bpms-hr-service/internal/models"
	"gorm.io/gorm"
)

// SalaryRepository handles database operations for salary management
type SalaryRepository struct {
	db *gorm.DB
}

// NewSalaryRepository creates a new salary repository
func NewSalaryRepository(db *gorm.DB) *SalaryRepository {
	return &SalaryRepository{db: db}
}

// CreateSalaryRecord creates a new salary record
func (r *SalaryRepository) CreateSalaryRecord(record *models.SalaryRecord) error {
	if err := r.db.Create(record).Error; err != nil {
		return fmt.Errorf("failed to create salary record: %w", err)
	}
	return nil
}

// GetSalaryRecordByID retrieves a salary record by ID
func (r *SalaryRepository) GetSalaryRecordByID(id string) (*models.SalaryRecord, error) {
	var record models.SalaryRecord
	if err := r.db.Preload("Employee").First(&record, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("salary record not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get salary record: %w", err)
	}
	return &record, nil
}

// GetCurrentSalary retrieves the current salary for an employee
func (r *SalaryRepository) GetCurrentSalary(employeeID string) (*models.SalaryRecord, error) {
	var record models.SalaryRecord
	now := time.Now()

	if err := r.db.Where("employee_id = ?", employeeID).
		Where("effective_from <= ?", now).
		Where("effective_to IS NULL OR effective_to > ?", now).
		Preload("Employee").
		First(&record).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("no active salary record found: %w", err)
		}
		return nil, fmt.Errorf("failed to get salary record: %w", err)
	}

	return &record, nil
}

// GetSalaryHistory retrieves salary history for an employee
func (r *SalaryRepository) GetSalaryHistory(employeeID string, offset int, limit int) ([]models.SalaryRecord, int64, error) {
	var records []models.SalaryRecord
	var total int64

	query := r.db.Where("employee_id = ?", employeeID)

	// Count total
	if err := query.Model(&models.SalaryRecord{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count records: %w", err)
	}

	// Fetch paginated
	if err := query.Preload("Employee").
		Offset(offset).Limit(limit).Order("effective_from DESC").Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get salary history: %w", err)
	}

	return records, total, nil
}

// UpdateSalaryRecord updates a salary record
func (r *SalaryRepository) UpdateSalaryRecord(record *models.SalaryRecord) error {
	if err := r.db.Save(record).Error; err != nil {
		return fmt.Errorf("failed to update salary record: %w", err)
	}
	return nil
}

// ArchiveSalaryRecord archives (sets end date) a salary record
func (r *SalaryRepository) ArchiveSalaryRecord(id string) error {
	if err := r.db.Model(&models.SalaryRecord{}).Where("id = ?", id).Update("effective_to", time.Now()).Error; err != nil {
		return fmt.Errorf("failed to archive salary record: %w", err)
	}
	return nil
}

// CreateBenefit creates a new benefit record
func (r *SalaryRepository) CreateBenefit(benefit *models.Benefit) error {
	if err := r.db.Create(benefit).Error; err != nil {
		return fmt.Errorf("failed to create benefit: %w", err)
	}
	return nil
}

// GetBenefitByID retrieves a benefit by ID
func (r *SalaryRepository) GetBenefitByID(id string) (*models.Benefit, error) {
	var benefit models.Benefit
	if err := r.db.Preload("Employee").First(&benefit, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("benefit not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get benefit: %w", err)
	}
	return &benefit, nil
}

// GetEmployeeBenefits retrieves all benefits for an employee
func (r *SalaryRepository) GetEmployeeBenefits(employeeID string) ([]models.Benefit, error) {
	var benefits []models.Benefit
	now := time.Now()

	// Get active benefits
	if err := r.db.Where("employee_id = ?", employeeID).
		Where("start_date <= ?", now).
		Where("end_date IS NULL OR end_date > ?", now).
		Preload("Employee").
		Find(&benefits).Error; err != nil {
		return nil, fmt.Errorf("failed to get benefits: %w", err)
	}

	return benefits, nil
}

// UpdateBenefit updates a benefit record
func (r *SalaryRepository) UpdateBenefit(benefit *models.Benefit) error {
	if err := r.db.Save(benefit).Error; err != nil {
		return fmt.Errorf("failed to update benefit: %w", err)
	}
	return nil
}

// ArchiveBenefit archives (sets end date) a benefit record
func (r *SalaryRepository) ArchiveBenefit(id string) error {
	if err := r.db.Model(&models.Benefit{}).Where("id = ?", id).Update("end_date", time.Now()).Error; err != nil {
		return fmt.Errorf("failed to archive benefit: %w", err)
	}
	return nil
}
