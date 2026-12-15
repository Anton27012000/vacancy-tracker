package storage

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"vacancy-tracker/internal/vacancy"
)

type JSONRepository struct {
	path string
}

func NewJSONRepository(path string) *JSONRepository {
	return &JSONRepository{
		path: path,
	}
}

func (r *JSONRepository) Load(ctx context.Context) ([]vacancy.Vacancy, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	data, err := os.ReadFile(r.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []vacancy.Vacancy{}, nil
		}
		return nil, err
	}

	var vacancies []vacancy.Vacancy

	if err = json.Unmarshal(data, &vacancies); err != nil {
		return nil, err
	}

	if vacancies == nil {
		vacancies = []vacancy.Vacancy{}
	}

	return vacancies, nil
}

func (r *JSONRepository) Save(ctx context.Context, vacancies []vacancy.Vacancy) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	data, err := json.MarshalIndent(vacancies, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Dir(r.path)

	if err = os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	if err = os.WriteFile(r.path, data, 0644); err != nil {
		return err
	}

	return nil
}
