package main

import (
	"context"
	"fmt"
	"os"

	"vacancy-tracker/internal/app"
	"vacancy-tracker/internal/cli"
	"vacancy-tracker/internal/storage"
)

func main() {
	ctx := context.Background()

	repo := storage.NewJSONRepository("data/vacancies.json")

	service := app.NewService(repo)

	if err := service.Load(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Не удалось загрузить вакансии: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Загружено вакансий: %d\n", len(service.List()))

	console := cli.New(service, os.Stdin, os.Stdout)

	if err := console.Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка приложения: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("До свидания!")
}
