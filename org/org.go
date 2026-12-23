package org

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/models"
)

var Company = laravel.Once(func(ctx context.Context) (models.Company, error) {
	return model.Query[models.Company]().OrderBy("id").First(ctx)
})

func CompanyID(ctx context.Context) (int64, error) {
	company, err := Company(ctx)
	if err != nil {
		return 0, err
	}

	return company.ID, nil
}
