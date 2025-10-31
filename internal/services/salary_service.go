package services

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/tvolodi/ai-bpms-hr-service/internal/models"
	"github.com/tvolodi/ai-bpms-hr-service/internal/repositories"
)

// SalaryService handles business logic for salary and benefits management
type SalaryService struct {
	salaryRepo   *repositories.SalaryRepository
	employeeRepo *repositories.EmployeeRepository
}

// NewSalaryService creates a new salary service
func NewSalaryService(salaryRepo *repositories.SalaryRepository, employeeRepo *repositories.EmployeeRepository) *SalaryService {
	return &SalaryService{
		salaryRepo:   salaryRepo,
		employeeRepo: employeeRepo,
	}
}

// CreateSalaryRecord creates a new salary record
func (s *SalaryService) CreateSalaryRecord(record *models.SalaryRecord) error {
	// Validate record
	if err := validateSalaryRecord(record); err != nil {
		return err
	}

	// Verify employee exists
	if _, err := s.employeeRepo.GetByID(record.EmployeeID); err != nil {
		return fmt.Errorf("employee not found: %w", err)
	}

	// Generate ID if not provided
	if record.ID == "" {
		record.ID = uuid.New().String()
	}

	// Archive previous salary record if exists
	currentSalary, err := s.salaryRepo.GetCurrentSalary(record.EmployeeID)
	if err == nil && currentSalary != nil {
		if err := s.salaryRepo.ArchiveSalaryRecord(currentSalary.ID); err != nil {
			return fmt.Errorf("failed to archive previous salary: %w", err)
		}
	}

	return s.salaryRepo.CreateSalaryRecord(record)
}

// GetSalaryRecord retrieves a salary record
func (s *SalaryService) GetSalaryRecord(id string) (*models.SalaryRecord, error) {
	if id == "" {
		return nil, fmt.Errorf("salary record ID cannot be empty")
	}
	return s.salaryRepo.GetSalaryRecordByID(id)
}

// GetCurrentSalary retrieves current salary for an employee
func (s *SalaryService) GetCurrentSalary(employeeID string) (*models.SalaryRecord, error) {
	if employeeID == "" {
		return nil, fmt.Errorf("employee ID cannot be empty")
	}

	// Verify employee exists
	if _, err := s.employeeRepo.GetByID(employeeID); err != nil {
		return nil, fmt.Errorf("employee not found: %w", err)
	}

	return s.salaryRepo.GetCurrentSalary(employeeID)
}

// ListSalaryHistory lists salary history for an employee
func (s *SalaryService) ListSalaryHistory(employeeID string, page int, pageSize int) ([]models.SalaryRecord, int64, error) {
	if employeeID == "" {
		return nil, 0, fmt.Errorf("employee ID cannot be empty")
	}

	// Verify employee exists
	if _, err := s.employeeRepo.GetByID(employeeID); err != nil {
		return nil, 0, fmt.Errorf("employee not found: %w", err)
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize
	return s.salaryRepo.GetSalaryHistory(employeeID, offset, pageSize)
}

// UpdateSalaryRecord updates a salary record
func (s *SalaryService) UpdateSalaryRecord(record *models.SalaryRecord) error {
	if record.ID == "" {
		return fmt.Errorf("salary record ID cannot be empty")
	}

	// Verify record exists
	existing, err := s.salaryRepo.GetSalaryRecordByID(record.ID)
	if err != nil {
		return fmt.Errorf("salary record not found: %w", err)
	}

	// Don't allow changes to archived records
	if existing.EffectiveTo != (time.Time{}) {
		return fmt.Errorf("cannot update archived salary record")
	}

	return s.salaryRepo.UpdateSalaryRecord(record)
}

// CreateBenefit creates a new benefit record
func (s *SalaryService) CreateBenefit(benefit *models.Benefit) error {
	// Validate benefit
	if err := validateBenefit(benefit); err != nil {
		return err
	}

	// Verify employee exists
	if _, err := s.employeeRepo.GetByID(benefit.EmployeeID); err != nil {
		return fmt.Errorf("employee not found: %w", err)
	}

	// Generate ID if not provided
	if benefit.ID == "" {
		benefit.ID = uuid.New().String()
	}

	return s.salaryRepo.CreateBenefit(benefit)
}

// GetBenefit retrieves a benefit
func (s *SalaryService) GetBenefit(id string) (*models.Benefit, error) {
	if id == "" {
		return nil, fmt.Errorf("benefit ID cannot be empty")
	}
	return s.salaryRepo.GetBenefitByID(id)
}

// ListEmployeeBenefits lists active benefits for an employee
func (s *SalaryService) ListEmployeeBenefits(employeeID string) ([]models.Benefit, error) {
	if employeeID == "" {
		return nil, fmt.Errorf("employee ID cannot be empty")
	}

	// Verify employee exists
	if _, err := s.employeeRepo.GetByID(employeeID); err != nil {
		return nil, fmt.Errorf("employee not found: %w", err)
	}

	return s.salaryRepo.GetEmployeeBenefits(employeeID)
}

// UpdateBenefit updates a benefit record
func (s *SalaryService) UpdateBenefit(benefit *models.Benefit) error {
	if benefit.ID == "" {
		return fmt.Errorf("benefit ID cannot be empty")
	}

	// Verify benefit exists
	existing, err := s.salaryRepo.GetBenefitByID(benefit.ID)
	if err != nil {
		return fmt.Errorf("benefit not found: %w", err)
	}

	// Don't allow changes to archived benefits
	if existing.EndDate != (time.Time{}) && existing.EndDate.Before(time.Now()) {
		return fmt.Errorf("cannot update archived benefit")
	}

	return s.salaryRepo.UpdateBenefit(benefit)
}

// ArchiveBenefit archives a benefit record
func (s *SalaryService) ArchiveBenefit(id string) error {
	if id == "" {
		return fmt.Errorf("benefit ID cannot be empty")
	}

	// Verify benefit exists
	if _, err := s.salaryRepo.GetBenefitByID(id); err != nil {
		return fmt.Errorf("benefit not found: %w", err)
	}

	return s.salaryRepo.ArchiveBenefit(id)
}

// validateSalaryRecord validates salary record data
func validateSalaryRecord(rec *models.SalaryRecord) error {
	if rec.EmployeeID == "" {
		return fmt.Errorf("employee ID is required")
	}
	if rec.BasicSalary <= 0 {
		return fmt.Errorf("basic salary must be greater than 0")
	}
	if rec.NetSalary <= 0 {
		return fmt.Errorf("net salary must be greater than 0")
	}
	if rec.EffectiveFrom.IsZero() {
		return fmt.Errorf("effective from date is required")
	}

	return nil
}

// validateBenefit validates benefit data
func validateBenefit(b *models.Benefit) error {
	if b.EmployeeID == "" {
		return fmt.Errorf("employee ID is required")
	}
	if b.BenefitType == "" {
		return fmt.Errorf("benefit type is required")
	}
	if b.Amount < 0 {
		return fmt.Errorf("benefit amount cannot be negative")
	}
	if b.StartDate.IsZero() {
		return fmt.Errorf("start date is required")
	}

	return nil
}
