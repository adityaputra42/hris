package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/access"
	"app/database/factories"
	"app/models"
	"app/support/rbac"
	"app/tests"
)

func hire(t *testing.T, client *laraveltest.Client, number string, mutate func(*models.Employee)) models.Employee {
	t.Helper()

	ctx := client.Context()

	company, err := model.Query[models.Company]().First(ctx)
	if err != nil {
		company = models.Company{Code: "HQ", LegalName: "PT Uji", Name: "Uji"}
		if err := model.Create(ctx, &company); err != nil {
			t.Fatal(err)
		}
	}

	employee := models.Employee{
		CompanyID:      company.ID,
		EmployeeNumber: number,
		FullName:       "Karyawan " + number,
		JoinDate:       date.Of(date.Now(ctx)),
	}

	if mutate != nil {
		mutate(&employee)
	}

	if err := model.Create(ctx, &employee); err != nil {
		t.Fatal(err)
	}

	return employee
}

func department(t *testing.T, client *laraveltest.Client, companyID int64, code string) models.Department {
	t.Helper()

	item := models.Department{CompanyID: companyID, Code: code, Name: code}
	if err := model.Create(client.Context(), &item); err != nil {
		t.Fatal(err)
	}

	return item
}

func TestDepartmentScopeLimitsWhatAManagerCanSee(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	first := hire(t, client, "E-0", nil)
	sales := department(t, client, first.CompanyID, "SALES")
	finance := department(t, client, first.CompanyID, "FIN")

	manager := hire(t, client, "E-1", func(e *models.Employee) {
		e.UserID = &user.ID
		e.DepartmentID = &sales.ID
	})
	colleague := hire(t, client, "E-2", func(e *models.Employee) { e.DepartmentID = &sales.ID })
	outsider := hire(t, client, "E-3", func(e *models.Employee) { e.DepartmentID = &finance.ID })

	giveRole(t, client, user, "dept_manager", map[string]string{rbac.EmployeeView: "department"})

	scope, err := access.Employees(client.Context(), user.ID, rbac.EmployeeView)
	if err != nil {
		t.Fatal(err)
	}

	if !scope.Allows(manager.ID) || !scope.Allows(colleague.ID) || scope.Allows(outsider.ID) {
		t.Fatal("a department scope should cover the department and nothing else")
	}

	client.ActingAs(&user).Get(fmt.Sprintf("/employees/%d", colleague.ID)).AssertOK().AssertInertia("Employees/Show")
	client.ActingAs(&user).Get(fmt.Sprintf("/employees/%d", outsider.ID)).AssertForbidden()
}

func TestTeamScopeFollowsTheReportingLine(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	lead := hire(t, client, "E-1", func(e *models.Employee) { e.UserID = &user.ID })
	report := hire(t, client, "E-2", func(e *models.Employee) { e.ManagerID = &lead.ID })
	indirect := hire(t, client, "E-3", func(e *models.Employee) { e.ManagerID = &report.ID })
	stranger := hire(t, client, "E-4", nil)

	giveRole(t, client, user, "lead", map[string]string{rbac.EmployeeView: "team"})

	scope, err := access.Employees(client.Context(), user.ID, rbac.EmployeeView)
	if err != nil {
		t.Fatal(err)
	}

	if !scope.Allows(report.ID) || !scope.Allows(indirect.ID) || scope.Allows(stranger.ID) {
		t.Fatal("a team scope should include direct and indirect reports only")
	}
}

func TestOwnScopeIsLimitedToTheUsersRecord(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	me := hire(t, client, "E-1", func(e *models.Employee) { e.UserID = &user.ID })
	other := hire(t, client, "E-2", nil)

	giveRole(t, client, user, "staff", map[string]string{rbac.EmployeeView: "own"})

	scope, err := access.Employees(client.Context(), user.ID, rbac.EmployeeView)
	if err != nil {
		t.Fatal(err)
	}

	if !scope.Allows(me.ID) || scope.Allows(other.ID) {
		t.Fatal("an own scope should cover only the user's own record")
	}
}
