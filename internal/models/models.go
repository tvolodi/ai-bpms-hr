package models

import (
	"time"
)

// Employee represents an employee in the organization
type Employee struct {
	ID               string      `json:"id" gorm:"primaryKey"`
	FirstName        string      `json:"first_name"`
	LastName         string      `json:"last_name"`
	Email            string      `json:"email" gorm:"uniqueIndex"`
	Phone            string      `json:"phone"`
	DepartmentID     string      `json:"department_id"`
	Department       *Department `json:"department,omitempty" gorm:"foreignKey:DepartmentID"`
	EmployeeType     string      `json:"employee_type"` // Full-time, Part-time, Contract, Intern
	Position         string      `json:"position"`
	HireDate         time.Time   `json:"hire_date"`
	DateOfBirth      time.Time   `json:"date_of_birth"`
	Gender           string      `json:"gender"`
	Address          string      `json:"address"`
	ManagerID        string      `json:"manager_id,omitempty"`
	EmploymentStatus string      `json:"employment_status"` // Active, Inactive, On Leave, Terminated
	Salary           float64     `json:"salary"`
	CreatedAt        time.Time   `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt        time.Time   `json:"updated_at" gorm:"autoUpdateTime"`
}

// Department represents an organizational department
type Department struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	ManagerID   string    `json:"manager_id,omitempty"`
	ParentID    string    `json:"parent_id,omitempty"` // For hierarchical departments
	Budget      float64   `json:"budget"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// SalaryRecord represents salary information for an employee
type SalaryRecord struct {
	ID            string    `json:"id" gorm:"primaryKey"`
	EmployeeID    string    `json:"employee_id"`
	Employee      *Employee `json:"employee,omitempty" gorm:"foreignKey:EmployeeID"`
	BasicSalary   float64   `json:"basic_salary"`
	HRA           float64   `json:"hra"` // House Rent Allowance
	DA            float64   `json:"da"`  // Dearness Allowance
	Bonus         float64   `json:"bonus"`
	Deductions    float64   `json:"deductions"`
	NetSalary     float64   `json:"net_salary"`
	EffectiveFrom time.Time `json:"effective_from"`
	EffectiveTo   time.Time `json:"effective_to,omitempty"`
	CreatedAt     time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// Benefit represents employee benefits (health insurance, retirement plans, etc.)
type Benefit struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	EmployeeID  string    `json:"employee_id"`
	Employee    *Employee `json:"employee,omitempty" gorm:"foreignKey:EmployeeID"`
	BenefitType string    `json:"benefit_type"` // Health Insurance, Retirement, Stock Options, etc.
	Description string    `json:"description"`
	Amount      float64   `json:"amount"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date,omitempty"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// LeaveType represents different types of leave available
type LeaveType struct {
	ID           string `json:"id" gorm:"primaryKey"`
	Name         string `json:"name"` // Vacation, Sick, Personal, Maternity, etc.
	AnnualQuota  int    `json:"annual_quota"`
	Carryforward bool   `json:"carryforward"` // Can unused days be carried forward?
	MaxCarryover int    `json:"max_carryover"`
}

// LeaveBalance tracks leave balance for each employee
type LeaveBalance struct {
	ID             string     `json:"id" gorm:"primaryKey"`
	EmployeeID     string     `json:"employee_id"`
	Employee       *Employee  `json:"employee,omitempty" gorm:"foreignKey:EmployeeID"`
	LeaveTypeID    string     `json:"leave_type_id"`
	LeaveType      *LeaveType `json:"leave_type,omitempty" gorm:"foreignKey:LeaveTypeID"`
	TotalAvailable int        `json:"total_available"`
	Used           int        `json:"used"`
	Pending        int        `json:"pending"`
	CarriedOver    int        `json:"carried_over"`
	Year           int        `json:"year"`
	UpdatedAt      time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
}

// LeaveRequest represents a request for leave by an employee
type LeaveRequest struct {
	ID           string     `json:"id" gorm:"primaryKey"`
	EmployeeID   string     `json:"employee_id"`
	Employee     *Employee  `json:"employee,omitempty" gorm:"foreignKey:EmployeeID"`
	LeaveTypeID  string     `json:"leave_type_id"`
	LeaveType    *LeaveType `json:"leave_type,omitempty" gorm:"foreignKey:LeaveTypeID"`
	StartDate    time.Time  `json:"start_date"`
	EndDate      time.Time  `json:"end_date"`
	NumberOfDays int        `json:"number_of_days"`
	Reason       string     `json:"reason"`
	Status       string     `json:"status"` // Pending, Approved, Rejected
	ApprovedBy   string     `json:"approved_by,omitempty"`
	ApprovedDate time.Time  `json:"approved_date,omitempty"`
	Comments     string     `json:"comments,omitempty"`
	CreatedAt    time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
}

// TrainingProgram represents a training program
type TrainingProgram struct {
	ID              string    `json:"id" gorm:"primaryKey"`
	Name            string    `json:"name"`
	Description     string    `json:"description"`
	Provider        string    `json:"provider"`
	Duration        int       `json:"duration"` // in hours
	Category        string    `json:"category"` // Technical, Soft Skills, Compliance, etc.
	Cost            float64   `json:"cost"`
	MaxParticipants int       `json:"max_participants"`
	StartDate       time.Time `json:"start_date"`
	EndDate         time.Time `json:"end_date"`
	CreatedAt       time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt       time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// TrainingEnrollment tracks employee enrollment in training programs
type TrainingEnrollment struct {
	ID              string           `json:"id" gorm:"primaryKey"`
	EmployeeID      string           `json:"employee_id"`
	Employee        *Employee        `json:"employee,omitempty" gorm:"foreignKey:EmployeeID"`
	TrainingID      string           `json:"training_id"`
	TrainingProgram *TrainingProgram `json:"training_program,omitempty" gorm:"foreignKey:TrainingID"`
	EnrollmentDate  time.Time        `json:"enrollment_date"`
	CompletionDate  time.Time        `json:"completion_date,omitempty"`
	Score           float64          `json:"score,omitempty"`
	Status          string           `json:"status"` // Enrolled, In Progress, Completed, Failed
	Certification   bool             `json:"certification"`
	CreatedAt       time.Time        `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt       time.Time        `json:"updated_at" gorm:"autoUpdateTime"`
}

// PerformanceReview represents an employee performance review
type PerformanceReview struct {
	ID                  string    `json:"id" gorm:"primaryKey"`
	EmployeeID          string    `json:"employee_id"`
	Employee            *Employee `json:"employee,omitempty" gorm:"foreignKey:EmployeeID"`
	ReviewerID          string    `json:"reviewer_id"`
	ReviewPeriod        string    `json:"review_period"`  // Q1 2024, Annual 2024, etc.
	OverallRating       float64   `json:"overall_rating"` // 1-5
	TechnicalSkills     float64   `json:"technical_skills"`
	SoftSkills          float64   `json:"soft_skills"`
	Productivity        float64   `json:"productivity"`
	Teamwork            float64   `json:"teamwork"`
	Comments            string    `json:"comments"`
	Strengths           string    `json:"strengths"`
	AreasForImprovement string    `json:"areas_for_improvement"`
	ReviewDate          time.Time `json:"review_date"`
	CreatedAt           time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt           time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// PerformanceGoal represents performance goals for an employee
type PerformanceGoal struct {
	ID             string    `json:"id" gorm:"primaryKey"`
	EmployeeID     string    `json:"employee_id"`
	Employee       *Employee `json:"employee,omitempty" gorm:"foreignKey:EmployeeID"`
	GoalTitle      string    `json:"goal_title"`
	Description    string    `json:"description"`
	Category       string    `json:"category"` // Technical, Leadership, Process Improvement, etc.
	TargetDate     time.Time `json:"target_date"`
	Priority       string    `json:"priority"` // High, Medium, Low
	Status         string    `json:"status"`   // Not Started, In Progress, Completed, Cancelled
	Progress       int       `json:"progress"` // 0-100 percentage
	SetDate        time.Time `json:"set_date"`
	LastReviewDate time.Time `json:"last_review_date,omitempty"`
	CreatedAt      time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt      time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// Attendance tracks employee attendance
type Attendance struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	EmployeeID   string    `json:"employee_id"`
	Employee     *Employee `json:"employee,omitempty" gorm:"foreignKey:EmployeeID"`
	Date         time.Time `json:"date"`
	CheckInTime  time.Time `json:"check_in_time,omitempty"`
	CheckOutTime time.Time `json:"check_out_time,omitempty"`
	Status       string    `json:"status"` // Present, Absent, Late, Half Day, Work From Home
	WorkedHours  float64   `json:"worked_hours"`
	CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}
