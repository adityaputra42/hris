package models

import (
	"time"

	"go.laravel.com/date"
)

type Employee struct {
	ID                int64      `json:"id"`
	CompanyID         int64      `json:"company_id"`
	UserID            *int64     `json:"user_id"`
	EmployeeNumber    string     `json:"employee_number"`
	FullName          string     `json:"full_name"`
	Email             *string    `json:"email"`
	Phone             *string    `json:"phone"`
	BirthPlace        *string    `json:"birth_place"`
	BirthDate         *date.Date `json:"birth_date"`
	Gender            *string    `json:"gender"`
	MaritalStatus     *string    `json:"marital_status"`
	Religion          *string    `json:"religion"`
	NationalID        *string    `json:"national_id"`
	TaxID             *string    `json:"tax_id"`
	BpjsEmploymentNo  *string    `json:"bpjs_employment_no"`
	BpjsHealthNo      *string    `json:"bpjs_health_no"`
	EmploymentStatus  string     `json:"employment_status" db:",default"`
	JoinDate          date.Date  `json:"join_date"`
	ProbationEndDate  *date.Date `json:"probation_end_date"`
	TerminationDate   *date.Date `json:"termination_date"`
	TerminationType   *string    `json:"termination_type"`
	TerminationReason *string    `json:"termination_reason"`
	BranchID          *int64     `json:"branch_id"`
	DepartmentID      *int64     `json:"department_id"`
	PositionID        *int64     `json:"position_id"`
	EmploymentTypeID  *int64     `json:"employment_type_id"`
	ManagerID         *int64     `json:"manager_id"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type EmployeeHistory struct {
	ID               int64     `json:"id"`
	EmployeeID       int64     `json:"employee_id"`
	ChangeType       string    `json:"change_type"`
	EffectiveDate    date.Date `json:"effective_date"`
	BranchID         *int64    `json:"branch_id"`
	DepartmentID     *int64    `json:"department_id"`
	PositionID       *int64    `json:"position_id"`
	EmploymentTypeID *int64    `json:"employment_type_id"`
	ManagerID        *int64    `json:"manager_id"`
	EmploymentStatus *string   `json:"employment_status"`
	Reason           *string   `json:"reason"`
	ChangedByUserID  *int64    `json:"changed_by_user_id"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type EmployeeBankAccount struct {
	ID            int64     `json:"id"`
	EmployeeID    int64     `json:"employee_id"`
	BankName      string    `json:"bank_name"`
	AccountNumber string    `json:"account_number"`
	AccountHolder string    `json:"account_holder"`
	BranchName    *string   `json:"branch_name"`
	IsPrimary     bool      `json:"is_primary" db:",default"`
	IsActive      bool      `json:"is_active" db:",default"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type EmployeeEmergencyContact struct {
	ID           int64     `json:"id"`
	EmployeeID   int64     `json:"employee_id"`
	Name         string    `json:"name"`
	Relationship string    `json:"relationship"`
	Phone        string    `json:"phone"`
	Address      *string   `json:"address"`
	IsPrimary    bool      `json:"is_primary" db:",default"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type DepartmentManager struct {
	ID           int64      `json:"id"`
	DepartmentID int64      `json:"department_id"`
	EmployeeID   int64      `json:"employee_id"`
	StartsOn     date.Date  `json:"starts_on"`
	EndsOn       *date.Date `json:"ends_on"`
	IsActing     bool       `json:"is_acting" db:",default"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
