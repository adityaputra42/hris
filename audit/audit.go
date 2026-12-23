package audit

import (
	"encoding/json"
	"reflect"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

var ignored = map[string]bool{"created_at": true, "updated_at": true, "password": true, "remember_token": true}

func Created(r *web.Request, action, subject string, id int64, after any) error {
	return record(r, action, subject, id, nil, snapshot(after))
}

func Updated(r *web.Request, action, subject string, id int64, before, after any) error {
	oldValues, newValues := changes(snapshot(before), snapshot(after))
	if len(newValues) == 0 {
		return nil
	}

	return record(r, action, subject, id, oldValues, newValues)
}

func Event(r *web.Request, action, subject string, id int64, details map[string]any) error {
	return record(r, action, subject, id, nil, details)
}

func record(r *web.Request, action, subject string, id int64, oldValues, newValues map[string]any) error {
	values := db.Values{
		"action":         action,
		"auditable_type": subject,
		"auditable_id":   id,
		"old_values":     jsonOrNil(oldValues),
		"new_values":     jsonOrNil(newValues),
		"ip_address":     r.IP(),
		"user_agent":     r.Header.Get("User-Agent"),
		"created_at":     time.Now(),
		"updated_at":     time.Now(),
	}

	if user := models.CurrentUser(r); user != nil {
		values["user_id"] = user.ID
	}

	return db.Table("audit_logs").Insert(r, values)
}

func jsonOrNil(values map[string]any) any {
	if len(values) == 0 {
		return nil
	}

	return db.NewJSON(values)
}

func snapshot(value any) map[string]any {
	if value == nil || reflect.ValueOf(value).Kind() == reflect.Pointer && reflect.ValueOf(value).IsNil() {
		return map[string]any{}
	}

	encoded, err := json.Marshal(value)
	if err != nil {
		return map[string]any{}
	}

	values := map[string]any{}
	if err := json.Unmarshal(encoded, &values); err != nil {
		return map[string]any{}
	}

	for key := range ignored {
		delete(values, key)
	}

	return values
}

func changes(before, after map[string]any) (map[string]any, map[string]any) {
	oldValues := map[string]any{}
	newValues := map[string]any{}

	for key, value := range after {
		if !reflect.DeepEqual(before[key], value) {
			oldValues[key] = before[key]
			newValues[key] = value
		}
	}

	return oldValues, newValues
}
