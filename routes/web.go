package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/access"
	"app/handlers/dashboard"
	"app/handlers/passwords"
	"app/handlers/roles"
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
}
