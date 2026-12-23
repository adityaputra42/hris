package employees

import (
	"context"
	"sort"

	"go.laravel.com/model"

	"app/master"
	"app/models"
)

var (
	genders        = []string{"male", "female"}
	maritalStatus  = []string{"single", "married", "divorced", "widowed"}
	religions      = []string{"islam", "christian", "catholic", "hindu", "buddhist", "confucian", "other"}
	startStatuses  = []string{"active", "probation"}
	changeStatuses = []string{"active", "probation", "suspended"}
)

var labels = map[string]string{
	"male": "Laki-laki", "female": "Perempuan",
	"single": "Belum menikah", "married": "Menikah", "divorced": "Cerai", "widowed": "Janda/Duda",
	"islam": "Islam", "christian": "Kristen", "catholic": "Katolik", "hindu": "Hindu",
	"buddhist": "Buddha", "confucian": "Konghucu", "other": "Lainnya",
	"active": "Aktif", "probation": "Masa percobaan", "suspended": "Dinonaktifkan sementara",
	"resigned": "Mengundurkan diri", "terminated": "Diberhentikan",
}

func choices(values ...string) []master.Option {
	options := make([]master.Option, len(values))
	for i, value := range values {
		options[i] = master.Option{Value: value, Label: labels[value]}
	}

	return options
}

type Lookups struct {
	Branches    map[int64]string
	Departments map[int64]string
	Positions   map[int64]string
	Types       map[int64]string
	Employees   map[int64]string
}

func LoadLookups(ctx context.Context) (Lookups, error) {
	var l Lookups

	branches, err := model.Query[models.Branch]().OrderBy("name").Get(ctx)
	if err != nil {
		return l, err
	}

	departments, err := model.Query[models.Department]().OrderBy("name").Get(ctx)
	if err != nil {
		return l, err
	}

	positions, err := model.Query[models.Position]().OrderBy("name").Get(ctx)
	if err != nil {
		return l, err
	}

	types, err := model.Query[models.EmploymentType]().OrderBy("name").Get(ctx)
	if err != nil {
		return l, err
	}

	people, err := model.Query[models.Employee]().OrderBy("full_name").Get(ctx)
	if err != nil {
		return l, err
	}

	l.Branches = make(map[int64]string, len(branches))
	for _, item := range branches {
		l.Branches[item.ID] = item.Name
	}

	l.Departments = make(map[int64]string, len(departments))
	for _, item := range departments {
		l.Departments[item.ID] = item.Name
	}

	l.Positions = make(map[int64]string, len(positions))
	for _, item := range positions {
		l.Positions[item.ID] = item.Name
	}

	l.Types = make(map[int64]string, len(types))
	for _, item := range types {
		l.Types[item.ID] = item.Name
	}

	l.Employees = make(map[int64]string, len(people))
	for _, item := range people {
		l.Employees[item.ID] = item.FullName
	}

	return l, nil
}

func Name(names map[int64]string, id *int64) string {
	if id == nil {
		return ""
	}

	return names[*id]
}

func optionsOf(names map[int64]string) []master.Option {
	options := make([]master.Option, 0, len(names))
	for id, name := range names {
		options = append(options, master.Option{Value: id, Label: name})
	}

	sort.Slice(options, func(i, j int) bool { return options[i].Label < options[j].Label })

	return options
}
