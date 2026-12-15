package repository

import (
	"context"

	"vacancy-tracker/internal/vacancy"
)

type Repository interface {
	Load(ctx context.Context) ([]vacancy.Vacancy, error)
	Save(ctx context.Context, vacancies []vacancy.Vacancy) error
}
