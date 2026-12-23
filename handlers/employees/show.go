package employees

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/models"
	"app/support/rbac"
)

func Show(r *web.Request) *web.Response {
	employee, err := model.FromRoute[models.Employee](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := access.AuthorizeEmployee(r, rbac.EmployeeView, employee.ID); err != nil {
		return web.Fail(err)
	}

	lookups, err := LoadLookups(r)
	if err != nil {
		return web.Fail(err)
	}

	abilities := map[string]bool{}

	for key, permission := range map[string]string{
		"update":    rbac.EmployeeUpdate,
		"terminate": rbac.EmployeeTerminate,
		"sensitive": rbac.EmployeeViewSensitive,
		"history":   rbac.EmployeeHistoryView,
	} {
		ok, err := access.CanForEmployee(r, permission, employee.ID)
		if err != nil {
			return web.Fail(err)
		}

		abilities[key] = ok
	}

	profile := map[string]any{
		"id":                 employee.ID,
		"employee_number":    employee.EmployeeNumber,
		"full_name":          employee.FullName,
		"email":              employee.Email,
		"phone":              employee.Phone,
		"birth_place":        employee.BirthPlace,
		"birth_date":         employee.BirthDate,
		"gender":             label(employee.Gender),
		"marital_status":     label(employee.MaritalStatus),
		"religion":           label(employee.Religion),
		"status":             employee.EmploymentStatus,
		"join_date":          employee.JoinDate,
		"probation_end_date": employee.ProbationEndDate,
		"termination_date":   employee.TerminationDate,
		"termination_reason": employee.TerminationReason,
		"branch":             Name(lookups.Branches, employee.BranchID),
		"department":         Name(lookups.Departments, employee.DepartmentID),
		"position":           Name(lookups.Positions, employee.PositionID),
		"employment_type":    Name(lookups.Types, employee.EmploymentTypeID),
		"manager":            Name(lookups.Employees, employee.ManagerID),
	}

	props := inertia.Props{"employee": profile, "abilities": abilities}

	if abilities["sensitive"] {
		profile["national_id"] = employee.NationalID
		profile["tax_id"] = employee.TaxID
		profile["bpjs_employment_no"] = employee.BpjsEmploymentNo
		profile["bpjs_health_no"] = employee.BpjsHealthNo

		accounts, err := model.Query[models.EmployeeBankAccount]().
			WhereEq("employee_id", employee.ID).
			OrderByDesc("is_primary").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}

		props["bankAccounts"] = accounts
	}

	contacts, err := model.Query[models.EmployeeEmergencyContact]().
		WhereEq("employee_id", employee.ID).
		OrderByDesc("is_primary").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	props["contacts"] = contacts

	if abilities["history"] {
		histories, err := model.Query[models.EmployeeHistory]().
			WhereEq("employee_id", employee.ID).
			OrderByDesc("effective_date").
			OrderByDesc("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}

		rows := make([]map[string]any, len(histories))
		for i, h := range histories {
			rows[i] = map[string]any{
				"id":              h.ID,
				"change_type":     h.ChangeType,
				"effective_date":  h.EffectiveDate,
				"department":      Name(lookups.Departments, h.DepartmentID),
				"position":        Name(lookups.Positions, h.PositionID),
				"branch":          Name(lookups.Branches, h.BranchID),
				"employment_type": Name(lookups.Types, h.EmploymentTypeID),
				"manager":         Name(lookups.Employees, h.ManagerID),
				"status":          h.EmploymentStatus,
				"reason":          h.Reason,
			}
		}

		props["histories"] = rows
	}

	if abilities["update"] || abilities["terminate"] {
		props["options"] = map[string]any{
			"branches":    optionsOf(lookups.Branches),
			"departments": optionsOf(lookups.Departments),
			"positions":   optionsOf(lookups.Positions),
			"types":       optionsOf(lookups.Types),
			"managers":    optionsOf(lookups.Employees),
			"statuses":    choices(changeStatuses...),
		}
		props["current"] = map[string]any{
			"branch_id":          employee.BranchID,
			"department_id":      employee.DepartmentID,
			"position_id":        employee.PositionID,
			"employment_type_id": employee.EmploymentTypeID,
			"manager_id":         employee.ManagerID,
			"employment_status":  employee.EmploymentStatus,
		}
	}

	return inertia.Render("Employees/Show", props)
}

func label(value *string) any {
	if value == nil {
		return nil
	}

	if text, ok := labels[*value]; ok {
		return text
	}

	return *value
}
