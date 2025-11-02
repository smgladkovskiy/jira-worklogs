package main

import (
	"context"
	"fmt"
	"os"

	"github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/application"
)

func main() {
	// Загружаем конфигурацию
	cfg, err := application.NewConfig("config.yaml")
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		os.Exit(1)
	}
	ctx := context.Background()

	// Создаем и инициализируем приложение
	ioc, err := application.NewIOCContainer(cfg)
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		os.Exit(1)
	}

	// Создаем и запускаем CLI
	cliApp, err := application.NewCLI(ioc)
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		os.Exit(1)
	}

	if err = cliApp.Run(ctx, cfg.Jira.Username, cfg.Jira.Email); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		os.Exit(1)
	}
}
