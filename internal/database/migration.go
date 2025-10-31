package migration

import (
	"fmt"

	"github.com/tvolodi/ai-bpms-hr-service/internal/models"
	"gorm.io/gorm"
)

// MigrateHRModels runs all HR-related migrations
func MigrateHRModels(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&models.Department{},
		&models.Employee{},
		&models.SalaryRecord{},
		&models.Benefit{},
		&models.LeaveType{},
		&models.LeaveBalance{},
		&models.LeaveRequest{},
		&models.TrainingProgram{},
		&models.TrainingEnrollment{},
		&models.PerformanceReview{},
	); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	// Create indexes for better query performance
	if err := createIndexes(db); err != nil {
		return fmt.Errorf("failed to create indexes: %w", err)
	}

	return nil
}

// createIndexes creates database indexes for frequently queried columns
func createIndexes(db *gorm.DB) error {
	// Employee indexes
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_employee_email ON employees(email)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_employee_department_id ON employees(department_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_employee_manager_id ON employees(manager_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_employee_status ON employees(employment_status)").Error; err != nil {
		return err
	}

	// Leave request indexes
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_leave_request_employee_id ON leave_requests(employee_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_leave_request_status ON leave_requests(status)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_leave_request_dates ON leave_requests(start_date, end_date)").Error; err != nil {
		return err
	}

	// Leave balance indexes
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_leave_balance_employee_id ON leave_balances(employee_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_leave_balance_year ON leave_balances(year)").Error; err != nil {
		return err
	}

	// Salary record indexes
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_salary_record_employee_id ON salary_records(employee_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_salary_record_effective ON salary_records(effective_from, effective_to)").Error; err != nil {
		return err
	}

	// Benefit indexes
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_benefit_employee_id ON benefits(employee_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_benefit_dates ON benefits(start_date, end_date)").Error; err != nil {
		return err
	}

	return nil
}

// SeedLeaveTypes seeds default leave types
func SeedLeaveTypes(db *gorm.DB) error {
	leaveTypes := []models.LeaveType{
		{
			ID:           "lt-vacation",
			Name:         "Vacation",
			AnnualQuota:  20,
			Carryforward: true,
			MaxCarryover: 5,
		},
		{
			ID:           "lt-sick",
			Name:         "Sick Leave",
			AnnualQuota:  10,
			Carryforward: true,
			MaxCarryover: 5,
		},
		{
			ID:           "lt-personal",
			Name:         "Personal Leave",
			AnnualQuota:  3,
			Carryforward: false,
			MaxCarryover: 0,
		},
		{
			ID:           "lt-maternity",
			Name:         "Maternity Leave",
			AnnualQuota:  180,
			Carryforward: false,
			MaxCarryover: 0,
		},
		{
			ID:           "lt-paternity",
			Name:         "Paternity Leave",
			AnnualQuota:  15,
			Carryforward: false,
			MaxCarryover: 0,
		},
		{
			ID:           "lt-bereavement",
			Name:         "Bereavement Leave",
			AnnualQuota:  5,
			Carryforward: false,
			MaxCarryover: 0,
		},
	}

	for _, lt := range leaveTypes {
		if err := db.FirstOrCreate(&lt, models.LeaveType{ID: lt.ID}).Error; err != nil {
			return fmt.Errorf("failed to seed leave type %s: %w", lt.Name, err)
		}
	}

	return nil
}
