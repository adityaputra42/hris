package seeders

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

func company(ctx context.Context) error {
	return model.Create(ctx, &models.Company{
		Code:      "HQ",
		LegalName: "PT Perusahaan Anda",
		Name:      "Perusahaan Anda",
	})
}
