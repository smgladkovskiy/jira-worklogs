# Contributing to Jira Worklog Tracker

Спасибо за интерес к проекту! Мы приветствуем любые предложения по улучшению.

## Как внести вклад

### Сообщить об ошибке

Если вы нашли ошибку, пожалуйста:

1. Проверьте, нет ли уже похожего issue
2. Создайте новый issue с описанием:
   - Что вы делали
   - Что ожидали увидеть
   - Что увидели на самом деле
   - Версия Go и ОС

### Предложить улучшение

Для предложения новой функциональности:

1. Создайте issue с меткой "enhancement"
2. Опишите, зачем это нужно
3. Предложите варианты реализации

### Внести изменения в код

1. **Fork проекта**
   ```bash
   git clone https://github.com/smgladkovskiy/jiraWorklog.git
   cd jiraWorklog
   ```

2. **Создайте ветку для изменений**
   ```bash
   git checkout -b feature/my-feature
   ```

3. **Внесите изменения**
   - Следуйте стилю кода проекта
   - Добавьте тесты для новой функциональности
   - Обновите документацию при необходимости

4. **Проверьте код**
   ```bash
   # Форматирование
   make fmt
   
   # Проверка
   make vet
   
   # Тесты
   make test
   
   # Сборка
   make build
   ```

5. **Commit изменений**
   ```bash
   git add .
   git commit -m "feat: добавил новую функцию X"
   ```
   
   Используйте [Conventional Commits](https://www.conventionalcommits.org/):
   - `feat:` - новая функция
   - `fix:` - исправление ошибки
   - `docs:` - изменения в документации
   - `refactor:` - рефакторинг кода
   - `test:` - добавление тестов
   - `chore:` - рутинные изменения

6. **Push и создайте Pull Request**
   ```bash
   git push origin feature/my-feature
   ```

## Архитектура проекта

Перед началом работы ознакомьтесь с [ARCHITECTURE_DIAGRAM.md](ARCHITECTURE_DIAGRAM.md).

Проект использует:
- **Clean Architecture** - чёткое разделение слоёв
- **CQRS** - разделение чтения и записи
- **Dependency Injection** - IoC контейнер для управления зависимостями
- **Interface Segregation** - узкие интерфейсы для каждого компонента

## Стиль кода

### Go

- Следуйте официальным [Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- Используйте `gofmt` для форматирования
- Экспортируемые функции должны иметь комментарии
- Избегайте `panic`, обрабатывайте ошибки явно

### Структура кода

```
internal/service/
├── queries/         # Только чтение данных
│   └── my_query/
│       ├── query.go    # DTO с валидацией
│       └── handler.go  # Логика обработки
├── commands/        # Только запись данных
│   └── my_command/
│       ├── command.go  # DTO с валидацией
│       └── handler.go  # Логика обработки
└── entities/        # Доменные модели (без логики)
```

### Naming Conventions

- **Packages**: snake_case (например: `get_issues`)
- **Types**: PascalCase (например: `QueryHandler`)
- **Functions**: camelCase для приватных, PascalCase для публичных
- **Interfaces**: по возможности с суффиксом `-er` (например: `IssueProvider`)

## Добавление новой функциональности

### Добавить новый Query

См. раздел "Расширяемость" в [ARCHITECTURE_DIAGRAM.md](ARCHITECTURE_DIAGRAM.md#расширяемость)

### Добавить новый Command

См. раздел "Расширяемость" в [ARCHITECTURE_DIAGRAM.md](ARCHITECTURE_DIAGRAM.md#расширяемость)

## Тестирование

- Пишите unit тесты для новой логики
- Используйте моки для внешних зависимостей
- Проверяйте граничные случаи
- Тестируйте обработку ошибок

Пример теста с моком:

```go
type mockJiraClient struct {
    searchIssuesFunc func(ctx context.Context, jql string, maxResults int) ([]entities.Issue, error)
}

func (m *mockJiraClient) SearchIssues(ctx context.Context, jql string, maxResults int) ([]entities.Issue, error) {
    return m.searchIssuesFunc(ctx, jql, maxResults)
}

func TestGetIssuesQuery(t *testing.T) {
    mock := &mockJiraClient{
        searchIssuesFunc: func(ctx context.Context, jql string, maxResults int) ([]entities.Issue, error) {
            return []entities.Issue{{Key: "TEST-1"}}, nil
        },
    }
    
    handler := NewQueryHandler(mock)
    // ... тест логики
}
```

## Документация

- Обновляйте README.md при добавлении новых функций
- Обновляйте ARCHITECTURE_DIAGRAM.md при изменении архитектуры
- Документируйте публичные API в коде
- Добавляйте примеры использования

## Вопросы?

Если у вас есть вопросы, создайте issue с меткой "question" или напишите в Discussions.

## Лицензия

Внося изменения, вы соглашаетесь, что они будут распространяться под лицензией MIT.

