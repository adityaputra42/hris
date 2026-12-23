package shifts

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/master"
	"app/models"
	"app/org"
	"app/support/rbac"
)

var resource = master.Resource{
	Title:      "Shift",
	Singular:   "Shift",
	Path:       "/shifts",
	Permission: rbac.ShiftManage,
	Columns: []master.Column{
		{Key: "code", Label: "Kode", Type: "text"},
		{Key: "name", Label: "Nama", Type: "text"},
		{Key: "hours", Label: "Jam kerja", Type: "text"},
		{Key: "late_tolerance_minutes", Label: "Toleransi terlambat (menit)", Type: "text"},
		{Key: "is_active", Label: "Status", Type: "bool"},
	},
}

var fields = []master.Field{
	{Name: "code", Label: "Kode", Type: "text"},
	{Name: "name", Label: "Nama", Type: "text"},
	{Name: "start_time", Label: "Jam masuk", Type: "time"},
	{Name: "end_time", Label: "Jam pulang", Type: "time"},
	{Name: "crosses_midnight", Label: "Shift melewati tengah malam", Type: "checkbox"},
	{Name: "is_flexible", Label: "Jam kerja fleksibel (tanpa hitungan terlambat)", Type: "checkbox"},
	{Name: "late_tolerance_minutes", Label: "Toleransi terlambat (menit)", Type: "number"},
	{Name: "early_leave_tolerance_minutes", Label: "Toleransi pulang cepat (menit)", Type: "number"},
	{Name: "is_active", Label: "Aktif", Type: "checkbox"},
}

type Form struct {
	Code                       string  `json:"code" transform:"uppercase"`
	Name                       string  `json:"name"`
	StartTime                  *string `json:"start_time"`
	EndTime                    *string `json:"end_time"`
	CrossesMidnight            bool    `json:"crosses_midnight"`
	IsFlexible                 bool    `json:"is_flexible"`
	LateToleranceMinutes       int     `json:"late_tolerance_minutes"`
	EarlyLeaveToleranceMinutes int     `json:"early_leave_tolerance_minutes"`
	IsActive                   bool    `json:"is_active"`
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	companyID, err := org.CompanyID(r)
	if err != nil {
		return validation.Rules{}, err
	}

	unique := model.Unique[models.Shift]("code").Where("company_id", companyID)
	if id, ok := master.RouteID(r, "shift"); ok {
		unique = unique.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(50), unique),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.StartTime, rule.DateFormat("15:04")),
		rule.Field(&f.EndTime, rule.DateFormat("15:04")),
		rule.Field(&f.LateToleranceMinutes, rule.Between(0, 240)),
		rule.Field(&f.EarlyLeaveToleranceMinutes, rule.Between(0, 240)),
	), nil
}

func validate(form Form) *web.Response {
	if !form.IsFlexible && (form.StartTime == nil || form.EndTime == nil) {
		return web.Invalid("start_time", "Jam masuk dan jam pulang wajib diisi untuk shift tidak fleksibel.")
	}

	return nil
}

func hhmm(value *string) any {
	if value == nil || len(*value) < 5 {
		return nil
	}

	return (*value)[:5]
}

func Index(r *web.Request) *web.Response {
	shifts, err := model.Query[models.Shift]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]map[string]any, len(shifts))
	for i, shift := range shifts {
		hours := "Fleksibel"
		if shift.StartTime != nil && shift.EndTime != nil && len(*shift.StartTime) >= 5 && len(*shift.EndTime) >= 5 {
			hours = (*shift.StartTime)[:5] + " - " + (*shift.EndTime)[:5]
		}

		rows[i] = map[string]any{
			"id":                     shift.ID,
			"code":                   shift.Code,
			"name":                   shift.Name,
			"hours":                  hours,
			"late_tolerance_minutes": shift.LateToleranceMinutes,
			"is_active":              shift.IsActive,
		}
	}

	return resource.Index(rows)
}

func Create(r *web.Request) *web.Response {
	values := map[string]any{"is_active": true, "late_tolerance_minutes": 0, "early_leave_tolerance_minutes": 0}

	return resource.Form("/shifts", "post", fields, values, false)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if response := validate(form); response != nil {
		return response
	}

	companyID, err := org.CompanyID(r)
	if err != nil {
		return web.Fail(err)
	}

	shift := models.Shift{
		CompanyID:                  companyID,
		Code:                       form.Code,
		Name:                       form.Name,
		StartTime:                  form.StartTime,
		EndTime:                    form.EndTime,
		CrossesMidnight:            form.CrossesMidnight,
		IsFlexible:                 form.IsFlexible,
		LateToleranceMinutes:       form.LateToleranceMinutes,
		EarlyLeaveToleranceMinutes: form.EarlyLeaveToleranceMinutes,
		IsActive:                   form.IsActive,
	}
	if err := model.Create(r, &shift); err != nil {
		return web.Fail(err)
	}

	if err := audit.Created(r, "shift.created", "shift", shift.ID, shift); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Shift berhasil ditambahkan.")

	return web.RedirectRoute("shifts.index")
}

func Edit(r *web.Request) *web.Response {
	shift, err := model.FromRoute[models.Shift](r)
	if err != nil {
		return web.Fail(err)
	}

	values := map[string]any{
		"code":                          shift.Code,
		"name":                          shift.Name,
		"start_time":                    hhmm(shift.StartTime),
		"end_time":                      hhmm(shift.EndTime),
		"crosses_midnight":              shift.CrossesMidnight,
		"is_flexible":                   shift.IsFlexible,
		"late_tolerance_minutes":        shift.LateToleranceMinutes,
		"early_leave_tolerance_minutes": shift.EarlyLeaveToleranceMinutes,
		"is_active":                     shift.IsActive,
	}

	return resource.Form("/shifts/"+r.PathValue("shift"), "put", fields, values, false)
}

func Update(r *web.Request) *web.Response {
	shift, err := model.FromRoute[models.Shift](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if response := validate(form); response != nil {
		return response
	}

	before := shift

	err = model.Update(r, &shift, db.Values{
		"code":                          form.Code,
		"name":                          form.Name,
		"start_time":                    form.StartTime,
		"end_time":                      form.EndTime,
		"crosses_midnight":              form.CrossesMidnight,
		"is_flexible":                   form.IsFlexible,
		"late_tolerance_minutes":        form.LateToleranceMinutes,
		"early_leave_tolerance_minutes": form.EarlyLeaveToleranceMinutes,
		"is_active":                     form.IsActive,
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := audit.Updated(r, "shift.updated", "shift", shift.ID, before, shift); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Shift berhasil diperbarui.")

	return web.RedirectRoute("shifts.index")
}
