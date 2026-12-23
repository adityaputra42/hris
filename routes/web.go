package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/access"
	"app/handlers/attendance"
	"app/handlers/attendancerecords"
	"app/handlers/auditlogs"
	"app/handlers/clockins"
	"app/handlers/clockouts"
	"app/handlers/branches"
	"app/handlers/company"
	"app/handlers/dashboard"
	"app/handlers/departments"
	"app/handlers/employeeassignments"
	"app/handlers/employeebankaccounts"
	"app/handlers/employeecontacts"
	"app/handlers/employees"
	"app/handlers/employeeterminations"
	"app/handlers/employmenttypes"
	"app/handlers/passwords"
	"app/handlers/positions"
	"app/handlers/roles"
	"app/handlers/shiftassignments"
	"app/handlers/shifts"
	"app/handlers/sessions"
	"app/handlers/useractivations"
	"app/handlers/users"
	"app/support/rbac"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Redirect("/", "/dashboard")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/password", passwords.Edit).Name("password.edit")
		route.Put("/password", passwords.Update).Name("password.update")

		route.Middleware(access.PasswordCurrent{}).Group(func(route *routing.Router) {
			route.Get("/dashboard", dashboard.Show).Name("dashboard")

			administration(route)
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

func administration(route *routing.Router) {
	can := func(permission string) *routing.Router {
		return route.Middleware(access.Require{Permission: permission})
	}

	can(rbac.UserView).Resource("users", routing.Resource{
		Index: users.Index,
	})
	can(rbac.UserCreate).Resource("users", routing.Resource{
		Create: users.Create,
		Store:  users.Store,
	})
	can(rbac.UserUpdate).Resource("users", routing.Resource{
		Edit:   users.Edit,
		Update: users.Update,
	})

	can(rbac.UserDeactivate).Prefix("/users/{user}").Name("users.").Singleton("activation", routing.Singleton{
		Store:   useractivations.Store,
		Destroy: useractivations.Destroy,
	})

	can(rbac.RoleView).Resource("roles", routing.Resource{
		Index: roles.Index,
	})
	can(rbac.RoleManage).Resource("roles", routing.Resource{
		Edit:   roles.Edit,
		Update: roles.Update,
	})

	can(rbac.CompanyView).Singleton("company", routing.Singleton{Edit: company.Edit})
	can(rbac.CompanyManage).Singleton("company", routing.Singleton{Update: company.Update})

	can(rbac.BranchView).Resource("branches", routing.Resource{Index: branches.Index})
	can(rbac.BranchManage).Resource("branches", routing.Resource{
		Create: branches.Create,
		Store:  branches.Store,
		Edit:   branches.Edit,
		Update: branches.Update,
	})

	can(rbac.DepartmentView).Resource("departments", routing.Resource{Index: departments.Index})
	can(rbac.DepartmentManage).Resource("departments", routing.Resource{
		Create: departments.Create,
		Store:  departments.Store,
		Edit:   departments.Edit,
		Update: departments.Update,
	})

	can(rbac.PositionView).Resource("positions", routing.Resource{Index: positions.Index})
	can(rbac.PositionManage).Resource("positions", routing.Resource{
		Create: positions.Create,
		Store:  positions.Store,
		Edit:   positions.Edit,
		Update: positions.Update,
	})

	can(rbac.EmploymentTypeView).Resource("employment-types", routing.Resource{Index: employmenttypes.Index})
	can(rbac.EmploymentTypeManage).Resource("employment-types", routing.Resource{
		Create: employmenttypes.Create,
		Store:  employmenttypes.Store,
		Edit:   employmenttypes.Edit,
		Update: employmenttypes.Update,
	})

	can(rbac.AuditLogView).Get("/audit-logs", auditlogs.Index).Name("audit-logs.index")

	can(rbac.EmployeeView).Resource("employees", routing.Resource{Index: employees.Index, Show: employees.Show})
	can(rbac.EmployeeCreate).Resource("employees", routing.Resource{Create: employees.Create, Store: employees.Store})
	can(rbac.EmployeeUpdate).Resource("employees", routing.Resource{Edit: employees.Edit, Update: employees.Update})

	member := func(permission string) *routing.Router {
		return can(permission).Prefix("/employees/{employee}").Name("employees.")
	}

	member(rbac.EmployeeUpdate).Resource("assignments", routing.Resource{Store: employeeassignments.Store})
	member(rbac.EmployeeTerminate).Singleton("termination", routing.Singleton{Store: employeeterminations.Store})

	member(rbac.EmployeeUpdate).Resource("bank-accounts", routing.Resource{Store: employeebankaccounts.Store})
	can(rbac.EmployeeUpdate).Resource("bank-accounts", routing.Resource{Destroy: employeebankaccounts.Destroy})

	member(rbac.EmployeeUpdate).Resource("emergency-contacts", routing.Resource{Store: employeecontacts.Store})
	can(rbac.EmployeeUpdate).Resource("emergency-contacts", routing.Resource{Destroy: employeecontacts.Destroy})

	can(rbac.AttendanceClock).Get("/attendance", attendance.Show).Name("attendance.show")
	can(rbac.AttendanceClock).Resource("clock-ins", routing.Resource{Store: clockins.Store})
	can(rbac.AttendanceClock).Resource("clock-outs", routing.Resource{Store: clockouts.Store})
	can(rbac.AttendanceView).Get("/attendance/records", attendancerecords.Index).Name("attendance.records")

	can(rbac.ShiftView).Resource("shifts", routing.Resource{Index: shifts.Index})
	can(rbac.ShiftManage).Resource("shifts", routing.Resource{
		Create: shifts.Create,
		Store:  shifts.Store,
		Edit:   shifts.Edit,
		Update: shifts.Update,
	})

	can(rbac.ScheduleView).Resource("shift-assignments", routing.Resource{
		Index:     shiftassignments.Index,
		Parameter: "employee_shift_assignment",
	})
	can(rbac.ScheduleManage).Resource("shift-assignments", routing.Resource{
		Create:    shiftassignments.Create,
		Store:     shiftassignments.Store,
		Destroy:   shiftassignments.Destroy,
		Parameter: "employee_shift_assignment",
	})
}
