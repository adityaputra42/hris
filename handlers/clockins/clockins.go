package clockins

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/handlers/attendance"
	"app/models"
)

type ClockIn struct {
	IdempotencyKey *string `json:"idempotency_key"`
}

func (f *ClockIn) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.IdempotencyKey, rule.Max(100)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ClockIn]()
	if err != nil {
		return web.Fail(err)
	}

	employee, found, err := attendance.EmployeeOf(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	if !found {
		return web.Invalid("clock", "Akun Anda belum terhubung ke data karyawan.")
	}

	if employee.EmploymentStatus == "resigned" || employee.EmploymentStatus == "terminated" {
		return web.Invalid("clock", "Karyawan sudah tidak aktif.")
	}

	if form.IdempotencyKey != nil {
		seen, err := model.Query[models.AttendanceEvent]().
			WhereEq("employee_id", employee.ID).
			WhereEq("idempotency_key", *form.IdempotencyKey).
			Exists(r)
		if err != nil {
			return web.Fail(err)
		}

		if seen {
			return web.Back()
		}
	}

	isOpen, err := model.Query[models.AttendanceSession]().
		WhereEq("employee_id", employee.ID).
		WhereEq("status", "open").
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}

	if isOpen {
		return web.Invalid("clock", "Anda sudah clock-in dan belum clock-out.")
	}

	location := attendance.Location(r)
	now := date.Now(r)
	workDate := date.Of(now.In(location))

	shift, err := attendance.AssignedShift(r, employee.ID, workDate, location)
	if err != nil {
		return web.Fail(err)
	}

	late := attendance.Rules(shift).Late(attendance.MinutesIntoWorkDate(now, workDate, location))

	sequence, err := model.Query[models.AttendanceSession]().
		WhereEq("employee_id", employee.ID).
		WhereEq("work_date", workDate).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	ip := r.IP()
	slot := 1

	err = db.Transaction(r, func(ctx context.Context) error {
		event := models.AttendanceEvent{
			EmployeeID:     employee.ID,
			EventType:      "clock_in",
			EventAt:        now,
			IdempotencyKey: form.IdempotencyKey,
			IPAddress:      &ip,
		}
		if err := model.Create(ctx, &event); err != nil {
			return err
		}

		session := models.AttendanceSession{
			EmployeeID:     employee.ID,
			WorkDate:       workDate,
			Sequence:       int(sequence) + 1,
			ClockInEventID: &event.ID,
			ClockInAt:      now,
			Status:         "open",
			OpenSlot:       &slot,
			LateMinutes:    late,
		}
		if shift != nil {
			session.ShiftID = &shift.ID
		}

		return model.Create(ctx, &session)
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := audit.Event(r, "attendance.clock_in", "employee", employee.ID, map[string]any{"late_minutes": late}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Clock-in berhasil.")

	return web.Back()
}
