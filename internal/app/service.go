package app

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"vacancy-tracker/internal/repository"
	"vacancy-tracker/internal/vacancy"
)

var ErrDuplicateVacancy = errors.New("vacancy already exists")

type Service struct {
	repo      repository.Repository
	vacancies []vacancy.Vacancy
}

func NewService(repo repository.Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) Load(ctx context.Context) error {
	vacancies, err := s.repo.Load(ctx)
	if err != nil {
		return fmt.Errorf("load vacancies: %w", err)
	}

	s.vacancies = vacancies
	return nil
}

func (s *Service) Add(ctx context.Context, v vacancy.Vacancy) error {
	if err := v.Validate(); err != nil {
		return err
	}

	for _, existing := range s.vacancies {
		sameCompany := strings.EqualFold(
			strings.TrimSpace(existing.Company),
			strings.TrimSpace(v.Company),
		)

		sameGrade := strings.EqualFold(strings.TrimSpace(existing.Grade), strings.TrimSpace(v.Grade))

		sameSalary := existing.Salary == v.Salary

		if sameCompany && sameGrade && sameSalary {
			return ErrDuplicateVacancy
		}
	}

	s.vacancies = append(s.vacancies, v)

	if err := s.repo.Save(ctx, s.vacancies); err != nil {
		s.vacancies = s.vacancies[:len(s.vacancies)-1]
		return fmt.Errorf("save vacancy: %w", err)
	}

	return nil
}

func (s *Service) List() []vacancy.Vacancy {
	result := make([]vacancy.Vacancy, len(s.vacancies))
	copy(result, s.vacancies)

	return result
}

func (s *Service) Top(n int) []vacancy.Vacancy {
	if n <= 0 {
		return []vacancy.Vacancy{}
	}

	result := s.List()

	sort.Slice(result, func(i, j int) bool {
		return result[i].Salary > result[j].Salary
	})

	if n > len(result) {
		n = len(result)
	}

	return result[:n]
}
