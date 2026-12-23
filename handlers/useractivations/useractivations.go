package useractivations

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &user, db.Values{"is_active": true}); err != nil {
		return web.Fail(err)
	}

	if err := audit.Event(r, "user.activated", "user", user.ID, nil); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Akun diaktifkan.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	if user.ID == models.CurrentUser(r).ID {
		return web.Fail(auth.Deny("Anda tidak dapat menonaktifkan akun sendiri."))
	}

	if err := model.Update(r, &user, db.Values{"is_active": false}); err != nil {
		return web.Fail(err)
	}

	if err := audit.Event(r, "user.deactivated", "user", user.ID, nil); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Akun dinonaktifkan.")

	return web.Back()
}
