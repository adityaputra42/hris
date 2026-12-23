package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type Shift struct {
	ID                         int64     `json:"id"`
	CompanyID                  int64     `json:"company_id"`
	Code                       string    `json:"code"`
	Name                       string    `json:"name"`
	StartTime                  *string   `json:"start_time"`
	EndTime                    *string   `json:"end_time"`
	CrossesMidnight            bool      `json:"crosses_midnight" db:",default"`
	IsFlexible                 bool      `json:"is_flexible" db:",default"`
	RequiredMinutes            *int      `json:"required_minutes"`
	LateToleranceMinutes       int       `json:"late_tolerance_minutes" db:",default"`
	EarlyLeaveToleranceMinutes int       `json:"early_leave_tolerance_minutes" db:",default"`
	IsActive                   bool      `json:"is_active" db:",default"`
	CreatedAt                  time.Time `json:"created_at"`
	UpdatedAt                  time.Time `json:"updated_at"`
}

type EmployeeShiftAssignment struct {
	ID               int64           `json:"id"`
	EmployeeID       int64           `json:"employee_id"`
	ShiftID          int64           `json:"shift_id"`
	StartDate        date.Date       `json:"start_date"`
	EndDate          *date.Date      `json:"end_date"`
	DaysOfWeek       *db.JSON[[]int] `json:"days_of_week"`
	Source           string          `json:"source" db:",default"`
	AssignedByUserID *int64          `json:"assigned_by_user_id"`
	Notes            *string         `json:"notes"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

type AttendanceEvent struct {
	ID             int64     `json:"id"`
	EmployeeID     int64     `json:"employee_id"`
	EventType      string    `json:"event_type"`
	EventAt        time.Time `json:"event_at"`
	Source         string    `json:"source" db:",default"`
	IdempotencyKey *string   `json:"idempotency_key"`
	IPAddress      *string   `json:"ip_address"`
	Notes          *string   `json:"notes"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type AttendanceSession struct {
	ID                int64      `json:"id"`
	EmployeeID        int64      `json:"employee_id"`
	WorkDate          date.Date  `json:"work_date"`
	Sequence          int        `json:"sequence" db:",default"`
	ShiftID           *int64     `json:"shift_id"`
	ClockInEventID    *int64     `json:"clock_in_event_id"`
	ClockOutEventID   *int64     `json:"clock_out_event_id"`
	ClockInAt         time.Time  `json:"clock_in_at"`
	ClockOutAt        *time.Time `json:"clock_out_at"`
	Status            string     `json:"status" db:",default"`
	OpenSlot          *int       `json:"open_slot"`
	WorkedMinutes     int        `json:"worked_minutes" db:",default"`
	LateMinutes       int        `json:"late_minutes" db:",default"`
	EarlyLeaveMinutes int        `json:"early_leave_minutes" db:",default"`
	IsManual          bool       `json:"is_manual" db:",default"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}
