package auditlogs

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Q    string `json:"q"`
	Page int    `json:"page"`
}

type userName struct {
	ID   int64
	Name string
}

type Row struct {
	ID            int64          `json:"id"`
	CreatedAt     time.Time      `json:"created_at"`
	User          string         `json:"user"`
	Action        string         `json:"action"`
	AuditableType string         `json:"auditable_type"`
	AuditableID   *int64         `json:"auditable_id"`
	IPAddress     *string        `json:"ip_address"`
	OldValues     map[string]any `json:"old_values"`
	NewValues     map[string]any `json:"new_values"`
}

func Index(r *web.Request) *web.Response {
	filters := Filters{Page: 1}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.AuditLog]().OrderByDesc("id")
	if filters.Q != "" {
		query = query.WhereLike("action", "%"+filters.Q+"%", false)
	}

	page, err := query.Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}

	ids := make([]int64, 0, len(page.Items()))
	for _, log := range page.Items() {
		if log.UserID != nil {
			ids = append(ids, *log.UserID)
		}
	}

	users, err := db.Table("users").WhereIn("id", ids).Select("id", "name").Get[userName](r)
	if err != nil {
		return web.Fail(err)
	}

	names := make(map[int64]string, len(users))
	for _, user := range users {
		names[user.ID] = user.Name
	}

	rows := page.Map(func(log models.AuditLog) Row {
		row := Row{
			ID:            log.ID,
			CreatedAt:     log.CreatedAt,
			Action:        log.Action,
			AuditableType: log.AuditableType,
			AuditableID:   log.AuditableID,
			IPAddress:     log.IPAddress,
		}

		if log.UserID != nil {
			row.User = names[*log.UserID]
		}

		if log.OldValues != nil {
			row.OldValues = log.OldValues.V
		}

		if log.NewValues != nil {
			row.NewValues = log.NewValues.V
		}

		return row
	})

	return inertia.Render("Audit/Index", inertia.Props{
		"logs":    rows.WithQueryString(),
		"filters": filters,
	})
}
