package application

import (
	"context"

	"github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/usecases"
	jiraWorklog "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/usecases/jira_worklog"
)

type Worklogger interface {
	Run(_ context.Context, authorEmail, authorName string) error
}

// CLI представляет интерфейс командной строки
type CLI struct {
	usecase Worklogger
}

// NewCLI создает новый CLI
func NewCLI(ioc *Container) (*CLI, error) {
	// Создаем usecase
	worklogUseCase, err := usecases.New[jiraWorklog.UseCase](
		jiraWorklog.WithTimeFormatter(ioc.TimeFormatter),
		jiraWorklog.WithGetIssuesQuery(ioc.Queries.GetIssues),
		jiraWorklog.WithGetWorklogsQuery(ioc.Queries.GetWorklogs),
		jiraWorklog.WithGetCommentsQuery(ioc.Queries.GetComments),
		jiraWorklog.WithSelectDateQuery(ioc.Queries.SelectDate),
		jiraWorklog.WithCollectTimeQuery(ioc.Queries.CollectTime),
		jiraWorklog.WithSelectTasksQuery(ioc.Queries.SelectTasks),
		jiraWorklog.WithConfirmWorklogsCommand(ioc.Commands.ConfirmWorklog),
		jiraWorklog.WithCreateWorklogCommand(ioc.Commands.CreateWorklog),
		jiraWorklog.WithUpdateWorklogCommand(ioc.Commands.UpdateWorklog),
	)
	if err != nil {
		return nil, err
	}

	return &CLI{
		usecase: worklogUseCase,
	}, nil
}

// Run запускает CLI приложение
func (c *CLI) Run(ctx context.Context, jiraUsername, jiraEmail string) error {
	return c.usecase.Run(ctx, jiraEmail, jiraUsername)
}
