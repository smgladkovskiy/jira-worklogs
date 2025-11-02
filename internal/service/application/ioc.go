package application

import (
	"fmt"
	"os"

	confirmworklog "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/commands/confirm_worklog"
	createworklog "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/commands/create_worklog"
	updateworklog "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/commands/update_worklog"
	collecttime "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/queries/collect_time"
	getcomments "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/queries/get_comments"
	getissues "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/queries/get_issues"
	getworklogs "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/queries/get_worklogs"
	selectdate "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/queries/select_date"
	selecttasks "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/queries/select_tasks"
	"github.com/smgladkovskiy/tasks/jiraWorklog/pkg/jira"
	timeformat "github.com/smgladkovskiy/tasks/jiraWorklog/pkg/time_format"
)

type Queries struct {
	CollectTime *collecttime.QueryHandler
	GetComments *getcomments.QueryHandler
	GetIssues   *getissues.QueryHandler
	GetWorklogs *getworklogs.QueryHandler
	SelectDate  *selectdate.QueryHandler
	SelectTasks *selecttasks.QueryHandler
}

type Commands struct {
	ConfirmWorklog *confirmworklog.CommandHandler
	CreateWorklog  *createworklog.CommandHandler
	UpdateWorklog  *updateworklog.CommandHandler
}

// Container представляет основное приложение с зарегистрированными компонентами
type Container struct {
	Queries       Queries
	Commands      Commands
	TimeFormatter *timeformat.TimeFormatter
}

// NewIOCContainer создает и инициализирует новое приложение
func NewIOCContainer(config *Config) (*Container, error) {
	// Создаем Jira клиент
	jiraClient, err := jira.NewClient(config.Jira)
	if err != nil {
		return nil, fmt.Errorf("failed to create Jira client: %w", err)
	}

	// Используем стандартные потоки ввода/вывода
	reader := os.Stdin
	writer := os.Stdout
	timeFormatter := timeformat.NewTimeFormatter(config.DailyTargetMins, config.TargetTolerance)

	return &Container{
		Queries: Queries{
			CollectTime: collecttime.NewQueryHandler(reader, writer),
			GetComments: getcomments.NewQueryHandler(jiraClient),
			GetIssues:   getissues.NewQueryHandler(jiraClient),
			GetWorklogs: getworklogs.NewQueryHandler(jiraClient),
			SelectDate:  selectdate.NewQueryHandler(reader, writer),
			SelectTasks: selecttasks.NewQueryHandler(reader, writer),
		},
		Commands: Commands{
			ConfirmWorklog: confirmworklog.NewCommandHandler(reader, writer, timeFormatter),
			CreateWorklog:  createworklog.NewCommandHandler(jiraClient),
			UpdateWorklog:  updateworklog.NewCommandHandler(jiraClient),
		},
		TimeFormatter: timeFormatter,
	}, nil
}
