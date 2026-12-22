package rbac_test

import (
	"testing"

	"app/support/rbac"
)

func TestMatrixOnlyGrantsKnownPermissions(t *testing.T) {
	known := map[string]bool{}
	for _, permission := range rbac.Permissions {
		if known[permission.Code] {
			t.Fatalf("duplicate permission %s", permission.Code)
		}

		known[permission.Code] = true
	}

	for role, grants := range rbac.Matrix {
		for code, scope := range grants {
			if !known[code] {
				t.Errorf("%s grants unknown permission %s", role, code)
			}

			if !scope.Valid() {
				t.Errorf("%s grants %s with invalid scope %q", role, code, scope)
			}
		}
	}
}

func TestSuperAdminHoldsEveryPermission(t *testing.T) {
	for _, permission := range rbac.Permissions {
		scope, ok := rbac.Allowed(rbac.SuperAdmin, permission.Code)
		if !ok || scope != rbac.ScopeAll {
			t.Errorf("super admin lacks %s", permission.Code)
		}
	}
}

func TestPayrollDutiesAreSeparated(t *testing.T) {
	for _, role := range rbac.Roles {
		if role.Code == rbac.SuperAdmin {
			continue
		}

		_, calculates := rbac.Allowed(role.Code, rbac.PayrollRunCalculate)
		_, approves := rbac.Allowed(role.Code, rbac.PayrollRunApprove)

		if calculates && approves {
			t.Errorf("%s may both calculate and approve payroll", role.Code)
		}
	}
}

func TestGrantsKeepTheWidestScope(t *testing.T) {
	grants := rbac.Grants{}
	grants.Add(rbac.AttendanceView, rbac.ScopeDepartment)
	grants.Add(rbac.AttendanceView, rbac.ScopeOwn)
	grants.Add(rbac.AttendanceView, rbac.ScopeCompany)

	scope, ok := grants.ScopeOf(rbac.AttendanceView)
	if !ok || scope != rbac.ScopeCompany {
		t.Fatalf("expected company scope, got %q", scope)
	}

	if grants.Can(rbac.PayslipView) {
		t.Fatal("payslip.view was never granted")
	}

	if !grants.Covers(rbac.AttendanceView, rbac.ScopeDepartment) {
		t.Fatal("company scope should cover department")
	}
}
