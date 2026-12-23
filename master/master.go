package master

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type Column struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Type  string `json:"type"`
}

type Option struct {
	Value any    `json:"value"`
	Label string `json:"label"`
}

type Field struct {
	Name    string   `json:"name"`
	Label   string   `json:"label"`
	Type    string   `json:"type"`
	Hint    string   `json:"hint,omitempty"`
	Options []Option `json:"options,omitempty"`
}

type Resource struct {
	Title      string   `json:"title"`
	Singular   string   `json:"singular"`
	Path       string   `json:"path"`
	Permission string   `json:"permission"`
	Columns    []Column `json:"columns"`
}

func (m Resource) Index(rows any) *web.Response {
	return inertia.Render("Master/Index", inertia.Props{"resource": m, "rows": rows})
}

func (m Resource) Form(action, method string, fields []Field, values map[string]any, readOnly bool) *web.Response {
	return inertia.Render("Master/Form", inertia.Props{
		"resource": m,
		"action":   action,
		"method":   method,
		"fields":   fields,
		"values":   values,
		"readOnly": readOnly,
	})
}

func RouteID(r *web.Request, param string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(param), 10, 64)

	return id, err == nil
}
