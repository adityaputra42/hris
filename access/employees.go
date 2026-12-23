package access

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/rbac"
)

const maxDepth = 25

type scopeKey struct {
	UserID     int64
	Permission string
}

type EmployeeScope struct {
	unrestricted bool
	ids          map[int64]struct{}
}

func (s *EmployeeScope) Unrestricted() bool {
	return s.unrestricted
}

func (s *EmployeeScope) Allows(employeeID int64) bool {
	if s.unrestricted {
		return true
	}

	_, ok := s.ids[employeeID]

	return ok
}

func (s *EmployeeScope) IDs() []int64 {
	return keys(s.ids)
}

func (s *EmployeeScope) Filter(query *model.Builder[models.Employee]) *model.Builder[models.Employee] {
	if s.unrestricted {
		return query
	}

	return query.WhereIn("id", keys(s.ids))
}

var employeeScopes = laravel.OnceFor(func(ctx context.Context, key scopeKey) (*EmployeeScope, error) {
	return resolveEmployees(ctx, key)
})

func Employees(ctx context.Context, userID int64, permission string) (*EmployeeScope, error) {
	return employeeScopes(ctx, scopeKey{UserID: userID, Permission: permission})
}

func resolveEmployees(ctx context.Context, key scopeKey) (*EmployeeScope, error) {
	none := &EmployeeScope{ids: map[int64]struct{}{}}

	grants, err := Grants(ctx, key.UserID)
	if err != nil {
		return nil, err
	}

	scope, ok := grants.ScopeOf(key.Permission)
	if !ok {
		return none, nil
	}

	if scope == rbac.ScopeCompany || scope == rbac.ScopeAll {
		return &EmployeeScope{unrestricted: true}, nil
	}

	me, err := model.Query[models.Employee]().WhereEq("user_id", key.UserID).First(ctx)
	if db.IsNotFound(err) {
		return none, nil
	}

	if err != nil {
		return nil, err
	}

	ids := map[int64]struct{}{me.ID: {}}

	switch scope {
	case rbac.ScopeTeam:
		err = addReports(ctx, ids, me.ID)
	case rbac.ScopeDepartment:
		err = addDepartments(ctx, ids, me)
	case rbac.ScopeBranch:
		err = addBranch(ctx, ids, me)
	}

	if err != nil {
		return nil, err
	}

	return &EmployeeScope{ids: ids}, nil
}

func addReports(ctx context.Context, ids map[int64]struct{}, managerID int64) error {
	frontier := []int64{managerID}

	for depth := 0; depth < maxDepth && len(frontier) > 0; depth++ {
		reports, err := model.Query[models.Employee]().WhereIn("manager_id", frontier).Pluck[int64](ctx, "id")
		if err != nil {
			return err
		}

		frontier = frontier[:0]

		for _, id := range reports {
			if _, seen := ids[id]; !seen {
				ids[id] = struct{}{}
				frontier = append(frontier, id)
			}
		}
	}

	return nil
}

func addDepartments(ctx context.Context, ids map[int64]struct{}, me models.Employee) error {
	today := date.Of(date.Now(ctx))

	managed, err := model.Query[models.DepartmentManager]().
		WhereEq("employee_id", me.ID).
		WhereLe("starts_on", today).
		WhereGroup(func(q *model.Builder[models.DepartmentManager]) *model.Builder[models.DepartmentManager] {
			return q.WhereNull("ends_on").OrWhereGe("ends_on", today)
		}).
		Pluck[int64](ctx, "department_id")
	if err != nil {
		return err
	}

	departments := map[int64]struct{}{}
	for _, id := range managed {
		departments[id] = struct{}{}
	}

	if me.DepartmentID != nil {
		departments[*me.DepartmentID] = struct{}{}
	}

	frontier := keys(departments)

	for depth := 0; depth < maxDepth && len(frontier) > 0; depth++ {
		children, err := model.Query[models.Department]().WhereIn("parent_id", frontier).Pluck[int64](ctx, "id")
		if err != nil {
			return err
		}

		frontier = frontier[:0]

		for _, id := range children {
			if _, seen := departments[id]; !seen {
				departments[id] = struct{}{}
				frontier = append(frontier, id)
			}
		}
	}

	members, err := model.Query[models.Employee]().WhereIn("department_id", keys(departments)).Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}

	for _, id := range members {
		ids[id] = struct{}{}
	}

	return nil
}

func addBranch(ctx context.Context, ids map[int64]struct{}, me models.Employee) error {
	if me.BranchID == nil {
		return nil
	}

	members, err := model.Query[models.Employee]().WhereEq("branch_id", *me.BranchID).Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}

	for _, id := range members {
		ids[id] = struct{}{}
	}

	return nil
}

func keys(set map[int64]struct{}) []int64 {
	out := make([]int64, 0, len(set))
	for id := range set {
		out = append(out, id)
	}

	return out
}

func CanForEmployee(ctx context.Context, permission string, employeeID int64) (bool, error) {
	user := models.CurrentUser(ctx)
	if user == nil {
		return false, nil
	}

	scope, err := Employees(ctx, user.ID, permission)
	if err != nil {
		return false, err
	}

	return scope.Allows(employeeID), nil
}

func AuthorizeEmployee(ctx context.Context, permission string, employeeID int64) error {
	allowed, err := CanForEmployee(ctx, permission, employeeID)
	if err != nil {
		return err
	}

	return auth.Allow(allowed)
}
