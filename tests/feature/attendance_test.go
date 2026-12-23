package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/support/rbac"
	"app/tests"
)

func TestEmployeesCanClockInAndOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	employee := hire(t, client, "E-1", func(e *models.Employee) { e.UserID = &user.ID })
	giveRole(t, client, user, "staff", map[string]string{rbac.AttendanceClock: "own"})

	acting := client.ActingAs(&user)

	acting.Post("/clock-ins", url.Values{}).AssertValid()

	session, err := model.Query[models.AttendanceSession]().WhereEq("employee_id", employee.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if session.Status != "open" || session.OpenSlot == nil {
		t.Fatalf("expected an open session, got status %q", session.Status)
	}

	acting.Post("/clock-ins", url.Values{}).AssertInvalid("clock")

	acting.Post("/clock-outs", url.Values{}).AssertValid()

	session, err = model.Query[models.AttendanceSession]().WhereEq("employee_id", employee.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if session.Status != "closed" || session.OpenSlot != nil || session.ClockOutAt == nil {
		t.Fatalf("expected a closed session, got status %q", session.Status)
	}

	acting.Post("/clock-outs", url.Values{}).AssertInvalid("clock")
}

func TestAccountsWithoutAnEmployeeCannotClockIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	giveRole(t, client, user, "staff", map[string]string{rbac.AttendanceClock: "own"})

	client.ActingAs(&user).Post("/clock-ins", url.Values{}).AssertInvalid("clock")
}

func TestClockingRequiresThePermission(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/clock-ins", url.Values{}).AssertForbidden()
}

func TestAttendanceRecordsAreLimitedToTheScope(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	hire(t, client, "E-1", func(e *models.Employee) { e.UserID = &user.ID })
	giveRole(t, client, user, "viewer", map[string]string{rbac.AttendanceView: "own"})

	client.ActingAs(&user).Get("/attendance/records").AssertOK().AssertInertia("Attendance/Records")
	client.ActingAs(&user).Get("/shifts").AssertForbidden()
}
