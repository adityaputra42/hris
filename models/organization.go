package models

import (
	"time"

	"go.laravel.com/db"
)

type Company struct {
	ID        int64     `json:"id"`
	Code      string    `json:"code"`
	LegalName string    `json:"legal_name"`
	Name      string    `json:"name"`
	TaxNumber *string   `json:"tax_number"`
	Email     *string   `json:"email"`
	Phone     *string   `json:"phone"`
	Address   *string   `json:"address"`
	Timezone  string    `json:"timezone" db:",default"`
	Currency  string    `json:"currency" db:",default"`
	IsActive  bool      `json:"is_active" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Branch struct {
	ID        int64     `json:"id"`
	CompanyID int64     `json:"company_id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Address   *string   `json:"address"`
	City      *string   `json:"city"`
	Province  *string   `json:"province"`
	Phone     *string   `json:"phone"`
	IsActive  bool      `json:"is_active" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Department struct {
	ID          int64     `json:"id"`
	CompanyID   int64     `json:"company_id"`
	BranchID    *int64    `json:"branch_id"`
	ParentID    *int64    `json:"parent_id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	IsActive    bool      `json:"is_active" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Position struct {
	ID           int64     `json:"id"`
	CompanyID    int64     `json:"company_id"`
	DepartmentID *int64    `json:"department_id"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	Level        int       `json:"level" db:",default"`
	Description  *string   `json:"description"`
	IsActive     bool      `json:"is_active" db:",default"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type EmploymentType struct {
	ID          int64     `json:"id"`
	CompanyID   int64     `json:"company_id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	IsActive    bool      `json:"is_active" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type AuditLog struct {
	ID            int64                    `json:"id"`
	CompanyID     *int64                   `json:"company_id"`
	UserID        *int64                   `json:"user_id"`
	Action        string                   `json:"action"`
	AuditableType string                   `json:"auditable_type"`
	AuditableID   *int64                   `json:"auditable_id"`
	OldValues     *db.JSON[map[string]any] `json:"old_values"`
	NewValues     *db.JSON[map[string]any] `json:"new_values"`
	IPAddress     *string                  `json:"ip_address"`
	UserAgent     *string                  `json:"user_agent"`
	RequestID     *string                  `json:"request_id"`
	CreatedAt     time.Time                `json:"created_at"`
	UpdatedAt     time.Time                `json:"updated_at"`
}
