package getissues

import (
	"context"
	"fmt"

	"github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/entities"
	timeformat "github.com/smgladkovskiy/tasks/jiraWorklog/pkg/time_format"
)

// IssueProvider интерфейс для получения задач
type IssueProvider interface {
	SearchIssues(ctx context.Context, jql string, maxResults int) ([]entities.Issue, error)
}

// QueryHandler представляет handler для получения задач
type QueryHandler struct {
	client IssueProvider
}

// NewQueryHandler создает новый handler
func NewQueryHandler(client IssueProvider) *QueryHandler {
	return &QueryHandler{
		client: client,
	}
}

// Handle выполняет запрос на получение задач за указанный день
func (h *QueryHandler) Handle(ctx context.Context, query Query) ([]entities.Issue, error) {
	// Ищем задачи, где мы assignee и:
	// 1. Статус не закрыт (открытые задачи)
	// 2. ИЛИ статус закрыт, но был закрыт сегодня
	jql := fmt.Sprintf(
		`assignee = currentUser() AND (status not in (Closed, Done, Resolved) OR (status in (Closed, Done, Resolved) AND status changed TO (Closed, Done, Resolved) DURING ("%s", "%s")))`,
		query.date.Format(timeformat.DateFormat), query.date.Format(timeformat.DateFormat),
	)

	return h.client.SearchIssues(ctx, jql, 100)
}
