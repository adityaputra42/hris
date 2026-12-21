package rbac

type Grants map[string]Scope

func (g Grants) Add(permission string, scope Scope) {
	if current, ok := g[permission]; ok && current.Covers(scope) {
		return
	}

	g[permission] = scope
}

func (g Grants) Can(permission string) bool {
	_, ok := g[permission]

	return ok
}

func (g Grants) ScopeOf(permission string) (Scope, bool) {
	scope, ok := g[permission]

	return scope, ok
}

func (g Grants) Covers(permission string, required Scope) bool {
	scope, ok := g[permission]

	return ok && scope.Covers(required)
}
