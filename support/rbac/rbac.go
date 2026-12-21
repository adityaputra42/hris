package rbac

type Scope string

const (
	ScopeOwn        Scope = "own"
	ScopeTeam       Scope = "team"
	ScopeDepartment Scope = "department"
	ScopeBranch     Scope = "branch"
	ScopeCompany    Scope = "company"
	ScopeAll        Scope = "all"
)

var scopeRank = map[Scope]int{
	ScopeOwn:        1,
	ScopeTeam:       2,
	ScopeDepartment: 3,
	ScopeBranch:     4,
	ScopeCompany:    5,
	ScopeAll:        6,
}

func (s Scope) Valid() bool {
	_, ok := scopeRank[s]

	return ok
}

func (s Scope) Covers(other Scope) bool {
	return scopeRank[s] >= scopeRank[other]
}

const (
	SuperAdmin        = "super_admin"
	HRAdmin           = "hr_admin"
	HRManager         = "hr_manager"
	DepartmentManager = "department_manager"
	PayrollAdmin      = "payroll_admin"
	Employee          = "employee"
)

type RoleDef struct {
	Code        string
	Name        string
	Description string
}

var Roles = []RoleDef{
	{SuperAdmin, "Super Admin", "Mengelola keseluruhan sistem"},
	{HRAdmin, "HR Admin", "Mengelola administrasi karyawan"},
	{HRManager, "HR Manager", "Mengelola kebijakan dan persetujuan HR"},
	{DepartmentManager, "Department Manager", "Mengelola karyawan dalam departemennya"},
	{PayrollAdmin, "Payroll Admin", "Mengelola penggajian"},
	{Employee, "Employee", "Mengakses informasi dan layanan karyawan"},
}

type PermissionDef struct {
	Code        string
	Name        string
	Description string
}

func (p PermissionDef) Module() string {
	for i := 0; i < len(p.Code); i++ {
		if p.Code[i] == '.' {
			return p.Code[:i]
		}
	}

	return p.Code
}

func (p PermissionDef) Action() string {
	for i := 0; i < len(p.Code); i++ {
		if p.Code[i] == '.' {
			return p.Code[i+1:]
		}
	}

	return ""
}
