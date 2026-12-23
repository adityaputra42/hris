package attendance

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/org"
	"app/support/workday"
)

func Location(ctx context.Context) *time.Location {
	company, err := org.Company(ctx)
	if err != nil {
		return time.UTC
	}

	location, err := time.LoadLocation(company.Timezone)
	if err != nil {
		return time.UTC
	}

	return location
}

func EmployeeOf(ctx context.Context, userID int64) (models.Employee, bool, error) {
	employee, err := model.Query[models.Employee]().WhereEq("user_id", userID).First(ctx)
	if db.IsNotFound(err) {
		return employee, false, nil
	}

	return employee, err == nil, err
}

func AssignedShift(ctx context.Context, employeeID int64, day date.Date, location *time.Location) (*models.Shift, error) {
	assignments, err := model.Query[models.EmployeeShiftAssignment]().
		WhereEq("employee_id", employeeID).
		WhereLe("start_date", day).
		WhereGroup(func(q *model.Builder[models.EmployeeShiftAssignment]) *model.Builder[models.EmployeeShiftAssignment] {
			return q.WhereNull("end_date").OrWhereGe("end_date", day)
		}).
		OrderByDesc("start_date").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	weekday := workday.Weekday(day.In(location).Weekday())

	for _, assignment := range assignments {
		if !worksOn(assignment, weekday) {
			continue
		}

		shift, err := model.Query[models.Shift]().Find(ctx, assignment.ShiftID)
		if err != nil {
			return nil, err
		}

		return &shift, nil
	}

	return nil, nil
}

func worksOn(assignment models.EmployeeShiftAssignment, weekday int) bool {
	if assignment.DaysOfWeek == nil || len(assignment.DaysOfWeek.V) == 0 {
		return true
	}

	for _, day := range assignment.DaysOfWeek.V {
		if day == weekday {
			return true
		}
	}

	return false
}

func Rules(shift *models.Shift) workday.Shift {
	if shift == nil {
		return workday.Shift{Flexible: true}
	}

	rules := workday.Shift{
		CrossesMidnight: shift.CrossesMidnight,
		Flexible:        shift.IsFlexible || shift.StartTime == nil || shift.EndTime == nil,
		LateTolerance:   shift.LateToleranceMinutes,
		EarlyTolerance:  shift.EarlyLeaveToleranceMinutes,
	}

	if shift.StartTime != nil {
		rules.Start = *shift.StartTime
	}

	if shift.EndTime != nil {
		rules.End = *shift.EndTime
	}

	return rules
}

func MinutesIntoWorkDate(moment time.Time, workDate date.Date, location *time.Location) int {
	return int(moment.In(location).Sub(workDate.In(location)).Minutes())
}

func Show(r *web.Request) *web.Response {
	location := Location(r)

	employee, found, err := EmployeeOf(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{"timezone": location.String(), "employee": nil}
	if !found {
		return inertia.Render("Attendance/Today", props)
	}

	today := date.Of(date.Now(r).In(location))

	open, err := model.Query[models.AttendanceSession]().
		WhereEq("employee_id", employee.ID).
		WhereEq("status", "open").
		First(r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}

	shift, err := AssignedShift(r, employee.ID, today, location)
	if err != nil {
		return web.Fail(err)
	}

	recent, err := model.Query[models.AttendanceSession]().
		WhereEq("employee_id", employee.ID).
		OrderByDesc("clock_in_at").
		Limit(14).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	props["employee"] = map[string]any{"id": employee.ID, "name": employee.FullName}
	props["shift"] = shift
	props["recent"] = recent

	if open.ID != 0 {
		props["open"] = open
	}

	return inertia.Render("Attendance/Today", props)
}
