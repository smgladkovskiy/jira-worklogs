# Архитектура проекта Jira Worklog Tracker

## Обзор архитектуры

Проект построен на принципах **Clean Architecture** и **CQRS** (Command Query Responsibility Segregation), что обеспечивает:
- Разделение ответственности между слоями
- Легкость тестирования
- Независимость от фреймворков
- Гибкость в изменении реализации

## Структура проекта

```
jiraWorklog/
├── cmd/cli/                    # Точка входа приложения
│   ├── main.go                 # Инициализация и запуск
├── internal/service/           # Бизнес-логика (защищённая)
│   ├── application/            # Слой приложения
│   │   ├── cli.go              # CLI интерфейс
│   │   ├── config.go           # Конфигурация приложения
│   │   └── ioc.go              # IoC контейнер (DI)
│   ├── usecases/               # Бизнес use cases
│   │   ├── configuration.go    # Конфигурация use cases
│   │   ├── errors.go           # Ошибки use cases
│   │   └── jira_worklog/       # Use case работы с worklog
│   │       ├── configuration.go
│   │       └── usecase.go      # Основная логика
│   ├── queries/                # CQRS: Queries (чтение)
│   │   ├── get_issues/         # Получение задач
│   │   ├── get_worklogs/       # Получение worklog
│   │   ├── get_comments/       # Получение комментариев
│   │   ├── select_date/        # Выбор даты
│   │   ├── select_tasks/       # Выбор задач
│   │   └── collect_time/       # Сбор времени
│   ├── commands/               # CQRS: Commands (запись)
│   │   ├── create_worklog/     # Создание worklog
│   │   ├── update_worklog/     # Обновление worklog
│   │   └── confirm_worklog/    # Подтверждение worklog
│   └── entities/               # Доменные сущности
│       ├── issue.go
│       ├── worklog.go
│       ├── comment.go
│       ├── history.go
│       └── task_activity.go
└── pkg/                        # Публичные пакеты
    ├── jira/                   # Клиент Jira API
    │   ├── client.go
    │   ├── config.go
    │   └── time.go
    ├── config/                 # Загрузка конфигурации
    │   └── config.go
    ├── time_format/            # Форматирование времени
    │   ├── constants.go
    │   └── formatter.go
    └── checker/                # Валидация структур
        └── check.go
```

## Диаграмма слоёв

```
┌──────────────────────────────────────────────────────────────┐
│                    PRESENTATION LAYER                        │
│                         (cmd/cli)                            │
│  ┌────────────────────────────────────────────────────────┐  │
│  │  CLI                                                   │  │
│  │  - Инициализация приложения                            │  │
│  │  - Запуск                                              │  │
│  └────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────┘
                            ↓
┌──────────────────────────────────────────────────────────────┐
│                    APPLICATION LAYER                         │
│                 (internal/service/application)               │
│  ┌────────────────────────────────────────────────────────┐  │
│  │  IoC Container (Dependency Injection)                  │  │
│  │  - Создание и регистрация всех зависимостей            │  │
│  │  - Инициализация Jira Client                           │  │
│  │  - Инициализация Queries                               │  │
│  │  - Инициализация Commands                              │  │
│  └────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────┘
                            ↓
┌──────────────────────────────────────────────────────────────┐
│                      USE CASE LAYER                          │
│              (internal/service/usecases/jira_worklog)        │
│  ┌────────────────────────────────────────────────────────┐  │
│  │  JiraWorklogUseCase                                    │  │
│  │  ┌──────────────────────────────────────────────────┐  │  │
│  │  │ Run()                                            │  │  │
│  │  │  1. Выбор даты (SelectDate Query)                │  │  │
│  │  │  2. Получение задач (GetIssues Query)            │  │  │
│  │  │  3. Анализ активности (analyzeActivities)        │  │  │
│  │  │  4. Выбор задач (SelectTasks Query)              │  │  │
│  │  │  5. Сбор времени (CollectTime Query)             │  │  │
│  │  │  6. Подтверждение (ConfirmWorklog Command)       │  │  │
│  │  │  7. Отправка (Create/UpdateWorklog Commands)     │  │  │
│  │  └──────────────────────────────────────────────────┘  │  │
│  └────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────┘
                            ↓
┌──────────────────────────────────────────────────────────────┐
│                    CQRS PATTERN LAYER                        │
│                  (internal/service/{queries,commands})       │
│  ┌─────────────────────┐  ┌──────────────────────────────┐   │
│  │  QUERIES (Read)     │  │  COMMANDS (Write)            │   │
│  ├─────────────────────┤  ├──────────────────────────────┤   │
│  │ • GetIssues         │  │ • CreateWorklog              │   │
│  │   - Handler         │  │   - Handler                  │   │
│  │   - Query DTO       │  │   - Command DTO              │   │
│  │                     │  │                              │   │
│  │ • GetWorklogs       │  │ • UpdateWorklog              │   │
│  │   - Handler         │  │   - Handler                  │   │
│  │   - Query DTO       │  │   - Command DTO              │   │
│  │                     │  │                              │   │
│  │ • GetComments       │  │ • ConfirmWorklog             │   │
│  │   - Handler         │  │   - Handler                  │   │
│  │   - Query DTO       │  │   - Command DTO              │   │
│  │                     │  │                              │   │
│  │ • SelectDate        │  │                              │   │
│  │ • SelectTasks       │  │                              │   │
│  │ • CollectTime       │  │                              │   │
│  └─────────────────────┘  └──────────────────────────────┘   │
└──────────────────────────────────────────────────────────────┘
                            ↓
┌──────────────────────────────────────────────────────────────┐
│                   INFRASTRUCTURE LAYER                       │
│                        (pkg/jira)                            │
│  ┌────────────────────────────────────────────────────────┐  │
│  │  Jira Client                                           │  │
│  │  - HTTP клиент с таймаутами                            │  │
│  │  - Basic Authentication                                │  │
│  │  - API v2/v3 поддержка                                 │  │
│  │  ┌──────────────────────────────────────────────────┐  │  │
│  │  │ API Methods:                                     │  │  │
│  │  │  • SearchIssues()                                │  │  │
│  │  │  • GetComments()                                 │  │  │
│  │  │  • GetWorklogs()                                 │  │  │
│  │  │  • CreateWorklog()                               │  │  │
│  │  │  • UpdateWorklog()                               │  │  │
│  │  └──────────────────────────────────────────────────┘  │  │
│  └────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────┘
                            ↓
┌──────────────────────────────────────────────────────────────┐
│                      DOMAIN LAYER                            │
│                  (internal/service/entities)                 │
│  ┌────────────────────────────────────────────────────────┐  │
│  │  Domain Entities (Pure Business Objects)               │  │
│  │  • Issue         - Задача Jira                         │  │
│  │  • Worklog       - Запись времени                      │  │
│  │  • Comment       - Комментарий                         │  │
│  │  • History       - История изменений                   │  │
│  │  • TaskActivity  - Активность по задаче                │  │
│  └────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────┘
                            ↓
                     ┌─────────────┐
                     │  Jira API   │
                     │  (External) │
                     └─────────────┘
```

## Поток данных (Data Flow)

```
┌─────────────┐
│    User     │
└──────┬──────┘
       │ Вводит команду
       ↓
┌─────────────────────┐
│   CLI (main.go)     │
│ - Загружает config  │
│ - Создаёт IoC       │
│ - Запускает UseCase │
└──────┬──────────────┘
       │
       ↓
┌─────────────────────────────────────────┐
│    UseCase.Run()                        │
├─────────────────────────────────────────┤
│ 1. SelectDate Query                     │
│    ↓ User вводит дату                   │
│                                         │
│ 2. GetIssues Query                      │
│    ↓ Jira Client → Jira API             │
│    ← Issues[]                           │
│                                         │
│ 3. analyzeActivities()                  │
│    ├→ GetWorklogs Query (для каждой)    │
│    │  ↓ Jira Client → Jira API          │
│    │  ← Worklog[]                       │
│    ├→ GetComments Query (для каждой)    │
│    │  ↓ Jira Client → Jira API          │
│    │  ← Comment[]                       │
│    └→ Анализ Changelog                  │
│    ← TaskActivity[]                     │
│                                         │
│ 4. SelectTasks Query                    │
│    ↓ User выбирает задачи               │
│    ← Selected indices                   │
│                                         │
│ 5. CollectTime Query                    │
│    ↓ User вводит время для каждой       │
│    ← Map[issueKey]timeSpent             │
│                                         │
│ 6. ConfirmWorklog Command               │
│    ↓ User подтверждает или редактирует  │
│    ← Подтверждено: true/false           │
│                                         │
│ 7. submitWorklogs()                     │
│    ├→ CreateWorklog Command (новые)     │
│    │  ↓ Jira Client → Jira API (POST)   │
│    └→ UpdateWorklog Command (existing)  │
│       ↓ Jira Client → Jira API (PUT)    │
│                                         │
│ ← Результат: Success/Fail counts        │
└─────────────────────────────────────────┘
       │
       ↓
┌─────────────┐
│ User видит  │
│  результат  │
└─────────────┘
```

## Зависимости между компонентами

```
main.go
    ↓
IoC Container (Application)
    ├→ Config (загружается из config.yaml + env)
    ├→ Jira Client
    │   └→ Jira Config
    ├→ TimeFormatter
    │   ├→ DailyTargetMins
    │   └→ TargetTolerance
    ├→ Queries (читающие операции)
    │   ├→ GetIssuesQuery(JiraClient)
    │   ├→ GetCommentsQuery(JiraClient)
    │   ├→ GetWorklogsQuery(JiraClient)
    │   ├→ SelectDateQuery(stdin, stdout)
    │   ├→ SelectTasksQuery(stdin, stdout)
    │   └→ CollectTimeQuery(stdin, stdout)
    ├→ Commands (пишущие операции)
    │   ├→ CreateWorklogCommand(JiraClient)
    │   ├→ UpdateWorklogCommand(JiraClient)
    │   └→ ConfirmWorklogCommand(stdin, stdout, TimeFormatter)
    └→ CLI
        └→ WorklogUseCase
            ├→ TimeFormatter
            ├→ GetIssuesQuery
            ├→ GetWorklogsQuery
            ├→ GetCommentsQuery
            ├→ SelectDateQuery
            ├→ SelectTasksQuery
            ├→ CollectTimeQuery
            ├→ ConfirmWorklogCommand
            ├→ CreateWorklogCommand
            └→ UpdateWorklogCommand
```

## Паттерны проектирования

### 1. Dependency Injection (IoC Container)
```go
// IoC Container создаёт и связывает все компоненты
func NewIOCContainer(config *Config) (*Container, error) {
    jiraClient, err := jira.NewClient(config.Jira)
    timeFormatter := timeformat.NewTimeFormatter(config.DailyTargetMins, config.TargetTolerance)
    
    return &Container{
        Queries: Queries{
            GetIssues:   getissues.NewQueryHandler(jiraClient),
            GetWorklogs: getworklogs.NewQueryHandler(jiraClient),
            // ... другие queries
        },
        Commands: Commands{
            CreateWorklog: createworklog.NewCommandHandler(jiraClient),
            UpdateWorklog: updateworklog.NewCommandHandler(jiraClient),
            // ... другие commands
        },
        TimeFormatter: timeFormatter,
    }, nil
}
```

### 2. Command Query Responsibility Segregation (CQRS)
```
Queries (Read - только чтение данных):
├── GetIssuesQuery      → Получение задач из Jira
├── GetCommentsQuery    → Получение комментариев
├── GetWorklogsQuery    → Получение существующих worklog
├── SelectDateQuery     → Интерактивный ввод даты
├── SelectTasksQuery    → Интерактивный выбор задач
└── CollectTimeQuery    → Интерактивный ввод времени

Commands (Write - изменение данных):
├── CreateWorklogCommand  → Создание новой worklog записи
├── UpdateWorklogCommand  → Обновление существующей записи
└── ConfirmWorklogCommand → Подтверждение с возможностью редактирования
```

### 3. Use Case Pattern
```go
// Координация всего бизнес-процесса
type UseCase struct {
    // Queries для чтения
    getIssuesQuery   *getIssues.QueryHandler
    getWorklogsQuery *getWorklogs.QueryHandler
    getCommentsQuery *getComments.QueryHandler
    // ...
    
    // Commands для записи
    createWorklogCommand *createWorklog.CommandHandler
    updateWorklogCommand *updateWorklog.CommandHandler
    // ...
}

func (uc *UseCase) Run(ctx context.Context, authorEmail, authorName string) error {
    // Оркестрация всех шагов бизнес-процесса
}
```

### 4. Repository Pattern (Jira Client)
```go
// Абстракция работы с внешним API
type Client struct {
    config     *Config
    httpClient *http.Client
}

// Унифицированные методы доступа к данным
func (c *Client) SearchIssues(ctx context.Context, jql string, maxResults int) ([]entities.Issue, error)
func (c *Client) GetWorklogs(ctx context.Context, issueKey string) ([]entities.Worklog, error)
func (c *Client) CreateWorklog(ctx context.Context, issueKey, timeSpent, started, comment string) error
```

### 5. Builder Pattern (для UseCase)
```go
// Функциональные опции для конфигурации
usecase.New[jiraWorklog.UseCase](
    jiraWorklog.WithTimeFormatter(ioc.TimeFormatter),
    jiraWorklog.WithGetIssuesQuery(ioc.Queries.GetIssues),
    jiraWorklog.WithCreateWorklogCommand(ioc.Commands.CreateWorklog),
    // ... другие зависимости
)
```

## Ключевые архитектурные решения

### Почему CQRS?
- **Разделение ответственности**: Queries не изменяют данные, Commands не читают
- **Упрощение тестирования**: Можно тестировать чтение и запись независимо
- **Масштабируемость**: Легко добавлять новые операции без изменения существующих
- **Ясность намерений**: Сразу понятно, изменяет ли операция данные

### Почему IoC Container?
- **Централизованное управление зависимостями**: Все создаётся в одном месте
- **Легкость замены реализаций**: Для тестов можно заменить реальный клиент на mock
- **Контроль жизненного цикла**: Объекты создаются один раз при инициализации
- **Явные зависимости**: Видно, что от чего зависит

### Почему Use Case Pattern?
- **Изоляция бизнес-логики**: Вся логика в одном месте, не размазана по коду
- **Переиспользуемость**: Можно использовать из CLI, API, тестов
- **Тестируемость**: Легко мокировать зависимости
- **Понятность**: Один UseCase = один бизнес-процесс

### Почему internal/service?
- **Защита внутренних API**: Код в `internal/` не может быть импортирован извне
- **Явное разделение**: `internal` = приватное, `pkg` = публичное
- **Безопасность рефакторинга**: Можно менять internal код без риска сломать внешних клиентов

### Почему отдельные пакеты для Query/Command?
- **Принцип единственной ответственности**: Каждый пакет делает одну вещь
- **Независимое развитие**: Можно менять GetIssues не трогая CreateWorklog
- **Переиспользуемость**: Queries можно использовать в разных Use Cases
- **Навигация по коду**: Легко найти нужную операцию

## Преимущества текущей архитектуры

✅ **Тестируемость**: Каждый компонент можно тестировать изолированно  
✅ **Поддерживаемость**: Ясная структура, легко найти нужный код  
✅ **Расширяемость**: Новые функции добавляются без изменения существующих  
✅ **Переиспользуемость**: Queries/Commands можно использовать в разных сценариях  
✅ **Читаемость**: Код организован по бизнес-функциям, а не техническим слоям  
✅ **Безопасность**: Внутренние API защищены через `internal/`  
✅ **Независимость**: Слои не знают о деталях реализации друг друга

---

**Легенда:**
- `→` - направление зависимости
- `↓` - поток данных
- `├→` - имеет зависимость
- `└→` - конечная зависимость

