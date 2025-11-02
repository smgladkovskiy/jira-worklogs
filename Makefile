.PHONY: build install clean test vet fmt help

BINARY_NAME=jira-worklog
BUILD_DIR=.
INSTALL_DIR=/usr/local/bin

help: ## Показать справку
	@echo "Доступные команды:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-15s %s\n", $$1, $$2}'

build: ## Собрать проект
	@echo "Сборка проекта..."
	go build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/cli
	@echo "✓ Готово: $(BUILD_DIR)/$(BINARY_NAME)"

install: build ## Установить в систему (требует sudo)
	@echo "Установка в $(INSTALL_DIR)..."
	sudo cp $(BUILD_DIR)/$(BINARY_NAME) $(INSTALL_DIR)/$(BINARY_NAME)
	sudo chmod +x $(INSTALL_DIR)/$(BINARY_NAME)
	@echo "✓ Установлено в $(INSTALL_DIR)/$(BINARY_NAME)"

clean: ## Удалить собранные файлы
	@echo "Очистка..."
	rm -f $(BUILD_DIR)/$(BINARY_NAME)
	@echo "✓ Готово"

test: ## Запустить тесты
	@echo "Запуск тестов..."
	go test -v ./...

vet: ## Запустить go vet
	@echo "Проверка кода..."
	go vet ./...

fmt: ## Форматировать код
	@echo "Форматирование кода..."
	go fmt ./...

run: build ## Собрать и запустить
	@echo "Запуск..."
	./$(BINARY_NAME)

deps: ## Установить зависимости
	@echo "Установка зависимостей..."
	go mod download
	go mod verify
	@echo "✓ Зависимости установлены"

tidy: ## Очистить зависимости
	@echo "Очистка зависимостей..."
	go mod tidy
	@echo "✓ Готово"

