package vacancy

import (
	"errors"
	"fmt"
)

var (
	ErrEmptyCompany  = errors.New("company is empty")
	ErrInvalidSalary = errors.New("salary must be positive")
	ErrUnknownGrade  = errors.New("unknown grade")
)

type Vacancy struct {
	Company string `json:"company"`
	Grade   string `json:"grade"`
	Salary  int    `json:"salary"`
}

type FieldError struct {
	Field string
	Err   error
}

func (e *FieldError) Error() string {
	return fmt.Sprintf("%s: %v", e.Field, e.Err)
}

func (e *FieldError) Unwrap() error {
	return e.Err
}

func (v Vacancy) Validate() error {
	var errs []error

	if v.Company == "" {
		errs = append(errs, &FieldError{
			Field: "company",
			Err:   ErrEmptyCompany,
		})
	}

	if v.Salary <= 0 {
		errs = append(errs, &FieldError{
			Field: "salary",
			Err:   ErrInvalidSalary,
		})
	}

	switch v.Grade {
	case "junior", "middle", "senior":
	default:
		errs = append(errs, &FieldError{
			Field: "grade",
			Err:   ErrUnknownGrade,
		})
	}

	return errors.Join(errs...)
}
