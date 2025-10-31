# HR Service - AI BPMS Backend

A domain service for Human Resources Management within the AI-BPMS platform, handling employee management, leave requests, salary administration, and benefits.

## Architecture

The HR Service is designed as a **domain service** (not a core service) within the BPMS architecture. This separation allows for:

- Independent scaling and deployment
- Clear separation of concerns from the core process engine
- Dedicated team ownership
- Technology flexibility if needed

```
domain-services/
├── hr-service/           ✅ This service
│   ├── cmd/             # Entry points
│   ├── internal/
│   │   ├── handlers/    # HTTP request handlers
│   │   ├── services/    # Business logic
│   │   ├── repositories/# Data access layer
│   │   ├── models/      # Domain models
│   │   ├── config/      # Configuration
│   │   └── database/    # Database utilities
│   ├── pkg/
│   │   └── api/         # API utilities (DTOs, middleware)
│   ├── configs/         # Configuration files
│   └── tests/           # Integration tests
└── ...other services
```

## Features

### 1. Employee Management
- **CRUD Operations**: Create, read, update, and soft-delete employees
- **Department Organization**: Organize employees by departments with hierarchical support
- **Manager Relationships**: Track reporting structures
- **Employment Status**: Track active, inactive, on-leave, and terminated statuses
- **Employee Search**: Filter by department, manager, or status

### 2. Leave Management
- **Leave Request Processing**: Submit, approve, and reject leave requests
- **Leave Balance Tracking**: Track annual quotas, used days, and carryover
- **Multiple Leave Types**: Support vacation, sick, personal, maternity/paternity, and bereavement leave
- **Approval Workflow**: Manager-based approval with audit trails
- **Leave Rules Engine**: Configurable annual quotas and carryover policies

### 3. Compensation Management
- **Salary Records**: Maintain salary history with effective dates
- **Salary Components**: Track basic, HRA, DA, bonus, and deductions
- **Salary Revisions**: Automatic archival of previous records on updates
- **Benefit Administration**: Manage health insurance, retirement, stock options, etc.
- **Audit Trail**: Complete history of all compensation changes

### 4. Training & Development
- **Training Programs**: Create and manage training programs
- **Enrollment Management**: Track employee participation
- **Certification Tracking**: Record completion and certification status

### 5. Performance Management
- **Performance Reviews**: Conduct regular performance evaluations
- **Rating System**: Track performance ratings and feedback

## API Endpoints

### Employee Management
```
POST   /api/v1/hr/employees              # Create employee
GET    /api/v1/hr/employees              # List all employees (paginated)
GET    /api/v1/hr/employees/:id          # Get employee details
PUT    /api/v1/hr/employees/:id          # Update employee
DELETE /api/v1/hr/employees/:id          # Terminate employee

GET    /api/v1/hr/employees/department/:departmentId  # List by department
GET    /api/v1/hr/employees/manager/:managerId        # List by manager
GET    /api/v1/hr/employees/status/:status            # List by status
```

### Leave Management
```
POST   /api/v1/hr/leave-requests          # Create leave request
GET    /api/v1/hr/leave-requests/:id      # Get leave request
GET    /api/v1/hr/leave-requests/employee/:employeeId  # List employee requests
GET    /api/v1/hr/leave-requests/pending  # List pending requests

PUT    /api/v1/hr/leave-requests/:id/approve  # Approve request
PUT    /api/v1/hr/leave-requests/:id/reject   # Reject request

GET    /api/v1/hr/leave-balance/:employeeId/:leaveTypeId    # Get balance
GET    /api/v1/hr/leave-balance/employee/:employeeId        # List all balances
GET    /api/v1/hr/leave-types             # List leave types
```

### Compensation Management
```
POST   /api/v1/hr/salary-records         # Create salary record
GET    /api/v1/hr/salary-records/:id     # Get salary record
GET    /api/v1/hr/salary-records/employee/:employeeId/current   # Current salary
GET    /api/v1/hr/salary-records/employee/:employeeId/history   # Salary history
PUT    /api/v1/hr/salary-records/:id     # Update salary record

POST   /api/v1/hr/benefits               # Create benefit
GET    /api/v1/hr/benefits/:id           # Get benefit
GET    /api/v1/hr/benefits/employee/:employeeId  # List employee benefits
PUT    /api/v1/hr/benefits/:id           # Update benefit
DELETE /api/v1/hr/benefits/:id           # Archive benefit
```

## Data Models

### Employee
```go
type Employee struct {
    ID                string      // Unique identifier
    FirstName         string
    LastName          string
    Email             string      // Unique
    Phone             string
    DepartmentID      string
    Position          string
    HireDate          time.Time
    DateOfBirth       time.Time
    Gender            string
    Address           string
    ManagerID         string      // Optional, for reporting structure
    EmploymentStatus  string      // active, inactive, on_leave, terminated
    Salary            float64
    CreatedAt         time.Time
    UpdatedAt         time.Time
}
```

### LeaveRequest
```go
type LeaveRequest struct {
    ID           string      // Unique identifier
    EmployeeID   string
    LeaveTypeID  string
    StartDate    time.Time
    EndDate      time.Time
    NumberOfDays int
    Reason       string
    Status       string      // pending, approved, rejected
    ApprovedBy   string      // User ID of approver
    ApprovedDate time.Time
    Comments     string
    CreatedAt    time.Time
    UpdatedAt    time.Time
}
```

### SalaryRecord
```go
type SalaryRecord struct {
    ID            string      // Unique identifier
    EmployeeID    string
    BasicSalary   float64
    HRA           float64     // House Rent Allowance
    DA            float64     // Dearness Allowance
    Bonus         float64
    Deductions    float64
    NetSalary     float64
    EffectiveFrom time.Time
    EffectiveTo   time.Time   // Null for current, set for archived
    CreatedAt     time.Time
    UpdatedAt     time.Time
}
```

## Configuration

The HR service is configured via `configs/config.yaml` or environment variables (prefix: `HR_`).

### Key Configuration Options

```yaml
# Server
server:
  host: 0.0.0.0
  port: 8081
  timeout: 30s

# Database
database:
  host: localhost
  port: 5432
  user: bpms_user
  password: bpms_pass
  dbname: ai_bpms_hr
  sslmode: disable
  max_connections: 25
  connection_timeout: 5s

# Cache (Redis)
cache:
  enabled: true
  host: localhost
  port: 6379
  db: 1
  ttl: 3600

# Message Queue (NATS)
nats:
  url: nats://localhost:4222
  subject_prefix: hr.service

# HR-specific Settings
hr:
  leave:
    default_annual_vacation_days: 20
    default_sick_days: 10
    default_personal_days: 3
```

## Development

### Prerequisites
- Go 1.21+
- PostgreSQL
- Redis (optional, for caching)
- NATS (for messaging)

### Setup

```bash
# Navigate to HR service
cd domain-services/hr-service

# Install dependencies
go mod download

# Run migrations
go run cmd/main.go migrate

# Start the service
go run cmd/main.go
```

### Project Structure

```
hr-service/
├── cmd/
│   └── main.go                    # Service entry point
├── internal/
│   ├── config/
│   │   └── config.go              # Configuration management
│   ├── database/
│   │   └── migration.go           # Database migrations
│   ├── models/
│   │   └── models.go              # Domain models
│   ├── repositories/
│   │   ├── employee_repository.go
│   │   ├── leave_repository.go
│   │   ├── salary_repository.go
│   │   └── department_repository.go
│   ├── services/
│   │   ├── employee_service.go
│   │   ├── leave_service.go
│   │   └── salary_service.go
│   └── handlers/
│       ├── employee_handler.go
│       ├── leave_handler.go
│       └── salary_handler.go
├── pkg/
│   └── api/                       # API utilities
├── configs/
│   └── config.yaml                # Configuration file
└── tests/                         # Integration tests
```

## Database Schema

The HR service automatically creates and manages the following tables:

- `employees` - Employee information
- `departments` - Department definitions
- `salary_records` - Salary history
- `benefits` - Employee benefits
- `leave_types` - Leave type definitions
- `leave_balances` - Annual leave tracking
- `leave_requests` - Leave request workflow
- `training_programs` - Training course catalog
- `training_enrollments` - Employee training participation
- `performance_reviews` - Performance evaluation records

All tables include audit fields (`created_at`, `updated_at`) and appropriate indexes for performance.

## Service Layer

Each domain (Employee, Leave, Salary) has a dedicated service layer that implements:

- **Data Validation**: Input validation before persistence
- **Business Rules**: Leave balance checks, salary archival, etc.
- **Error Handling**: Comprehensive error messages
- **Transaction Management**: Data consistency

Example:
```go
// EmployeeService provides employee management logic
type EmployeeService struct {
    employeeRepo   *repositories.EmployeeRepository
    departmentRepo *repositories.DepartmentRepository
}

func (s *EmployeeService) CreateEmployee(emp *models.Employee) error {
    // Validate employee data
    // Verify department exists
    // Generate ID
    // Persist to database
}
```

## Error Handling

All endpoints return proper HTTP status codes:

- `200 OK` - Successful GET, PUT
- `201 Created` - Successful POST
- `204 No Content` - Successful DELETE
- `400 Bad Request` - Invalid input
- `404 Not Found` - Resource not found
- `500 Internal Server Error` - Server error

Error responses include descriptive messages:
```json
{
  "error": "Employee not found"
}
```

## Testing

Integration tests should cover:

- CRUD operations for each domain
- Business rule enforcement
- Error conditions
- Pagination and filtering
- Leave balance calculations
- Salary archival on updates

## Performance Considerations

1. **Indexing**: Strategic indexes on frequently queried columns
   - Employee email, department, manager, status
   - Leave request dates, status, employee
   - Salary effective dates

2. **Pagination**: All list endpoints support pagination
   - Default page size: 20
   - Maximum page size: 100

3. **Caching**: Redis integration for frequently accessed data
   - Employee lookups
   - Leave balances
   - Salary information

4. **Connection Pooling**: Configured database connection pool
   - Max connections: 25
   - Connection timeout: 5s

## Integration Points

### Database
- Connects to PostgreSQL via GORM
- Automatic schema migration
- Connection pooling

### Message Queue
- NATS integration for event publishing
- Subject prefix: `hr.service`
- Topics:
  - `hr.service.employee.created`
  - `hr.service.leave.requested`
  - `hr.service.leave.approved`
  - `hr.service.salary.updated`

### Other Services
- **Process Engine**: Trigger workflows for leave requests
- **Notification Service**: Notify managers of leave requests
- **Analytics Service**: HR metrics and dashboards

## Future Enhancements

1. **Attendance Tracking**: Clock-in/clock-out system
2. **Performance Management**: 360-degree feedback
3. **Recruitment Module**: Job postings and applicant tracking
4. **Payroll Integration**: Automated salary disbursement
5. **Organization Chart**: Visual org structure
6. **Employee Self-Service**: Portal for employees
7. **Advanced Analytics**: HR dashboards and reports
8. **Compliance Reporting**: Statutory compliances

## License

[Same as AI-BPMS Backend]

## Support

For issues or questions, contact the HR service team or open an issue in the repository.
