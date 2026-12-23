package clockouts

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

type ClockOut struct {
	IdempotencyKey *string `json:"idempotency_key"`
}

func (f *ClockOut) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.IdempotencyKey, rule.Max(100)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ClockOut]()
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

	session, err := model.Query[models.AttendanceSession]().
		WhereEq("employee_id", employee.ID).
		WhereEq("status", "open").
		First(r)
	if db.IsNotFound(err) {
		return web.Invalid("clock", "Belum ada clock-in yang terbuka.")
	}

	if err != nil {
		return web.Fail(err)
	}

	location := attendance.Location(r)
	now := date.Now(r)

	var shift *models.Shift
	if session.ShiftID != nil {
		found, err := model.Query[models.Shift]().Find(r, *session.ShiftID)
		if err != nil {
			return web.Fail(err)
		}

		shift = &found
	}

	early := attendance.Rules(shift).EarlyLeave(attendance.MinutesIntoWorkDate(now, session.WorkDate, location))
	worked := int(now.Sub(session.ClockInAt).Minutes())
	ip := r.IP()

	err = db.Transaction(r, func(ctx context.Context) error {
		event := models.AttendanceEvent{
			EmployeeID:     employee.ID,
			EventType:      "clock_out",
			EventAt:        now,
			IdempotencyKey: form.IdempotencyKey,
			IPAddress:      &ip,
		}
		if err := model.Create(ctx, &event); err != nil {
			return err
		}

		return model.Update(ctx, &session, db.Values{
			"clock_out_event_id":  event.ID,
			"clock_out_at":        now,
			"status":              "closed",
			"open_slot":           nil,
			"worked_minutes":      worked,
			"early_leave_minutes": early,
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	err = audit.Event(r, "attendance.clock_out", "employee", employee.ID, map[string]any{"worked_minutes": worked})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Clock-out berhasil.")

	return web.Back()
}
