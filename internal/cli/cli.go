package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"vacancy-tracker/internal/app"
	"vacancy-tracker/internal/vacancy"
)

type CLI struct {
	service *app.Service
	in      io.Reader
	out     io.Writer
}

func New(service *app.Service, in io.Reader, out io.Writer) *CLI {
	return &CLI{
		service: service,
		in:      in,
		out:     out,
	}
}

func (c *CLI) Run(ctx context.Context) error {
	scanner := bufio.NewScanner(c.in)

	c.printHelp()

	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return err
		}

		parts := strings.Fields(scanner.Text())

		if len(parts) == 0 {
			continue
		}

		switch parts[0] {
		case "add":
			c.add(ctx, parts)

		case "list":
			c.list(parts)

		case "top":
			c.top(parts)

		case "help":
			c.printHelp()

		case "exit":
			return nil

		default:
			fmt.Fprintln(c.out, "Неизвестная команда. Введите help.")
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read input: %w", err)
	}

	return nil
}

func (c *CLI) add(ctx context.Context, parts []string) {
	if len(parts) != 4 {
		fmt.Fprintln(c.out, `Ошибка: неверный формат команды add.

Ожидаемый формат:
  add <компания> <грейд> <зарплата>

Если название компании состоит из нескольких слов,
используй нижнее подчеркивание вместо пробелов.

Пример:
  add Рога_и_Копыта senior 1000000`)
		return
	}

	company := parts[1]

	salary, err := strconv.Atoi(parts[3])
	if err != nil {
		fmt.Fprintln(c.out, "Ошибка: зарплата должна быть целым числом.")
		fmt.Fprintln(c.out, "Пример: add Google senior 450000")
		return
	}

	v := vacancy.Vacancy{
		Company: strings.ReplaceAll(company, "_", " "),
		Grade:   strings.ToLower(parts[2]),
		Salary:  salary,
	}

	if err = c.service.Add(ctx, v); err != nil {
		if errors.Is(err, app.ErrDuplicateVacancy) {
			fmt.Fprintln(c.out, "Ошибка: такая вакансия уже существует.")
			return
		}

		if fieldErr, ok := errors.AsType[*vacancy.FieldError](err); ok {
			fmt.Fprintf(c.out, "Ошибка в поле %s: %v\n", fieldErr.Field, fieldErr.Err)
			return
		}

		fmt.Fprintf(c.out, "Не удалось добавить вакансию: %v\n", err)
		return
	}

	fmt.Fprintln(c.out, "Вакансия успешно добавлена.")
}

func (c *CLI) list(parts []string) {
	if len(parts) != 1 {
		fmt.Fprintln(c.out, "Использование: list")
		return
	}

	vacancies := c.service.List()

	if len(vacancies) == 0 {
		fmt.Fprintln(c.out, "Список вакансий пуст")
		return
	}

	c.printVacancies(vacancies)
}

func (c *CLI) top(parts []string) {
	if len(parts) != 2 {
		fmt.Fprintln(c.out, "Использование: top <N>")
		return
	}

	n, err := strconv.Atoi(parts[1])
	if err != nil || n <= 0 {
		fmt.Fprintln(c.out, "Ошибка: N должно быть положительным целым числом")
		return
	}

	vacancies := c.service.Top(n)

	if len(vacancies) == 0 {
		fmt.Fprintln(c.out, "Список вакансий пуст")
		return
	}

	c.printVacancies(vacancies)
}

func (c *CLI) printVacancies(vacancies []vacancy.Vacancy) {
	fmt.Fprintf(c.out, "%-20s %-10s %12s\n", "Компания", "Грейд", "Зарплата")
	fmt.Fprintln(c.out, strings.Repeat("-", 46))

	for _, v := range vacancies {
		fmt.Fprintf(c.out, "%-20s %-10s %12d\n",
			v.Company,
			v.Grade,
			v.Salary,
		)
	}
}

func (c *CLI) printHelp() {
	fmt.Fprintln(c.out, `
Команды:
  add <компания> <грейд> <зарплата> — добавить вакансию
  list                              — показать все вакансии
  top <N>                           — показать N лучших вакансий
  help                              — показать помощь
  exit                              — завершить программу

Важно:
  Если название компании состоит из нескольких слов,
  используй нижнее подчеркивание вместо пробелов.

Примеры:
  add Google senior 450000
  add Рога_и_Копыта senior 1000000
  add Bank_of_America middle 350000
  top 3`)
}
