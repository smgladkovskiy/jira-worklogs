package getworklogs

import (
	"context"

	"github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/entities"
)

// WorklogProvider интерфейс для получения worklog записей
type WorklogProvider interface {
	GetWorklogs(ctx context.Context, issueKey string) ([]entities.Worklog, error)
}

// QueryHandler представляет handler для получения worklog записей
type QueryHandler struct {
	client WorklogProvider
}

// NewQueryHandler создает новый handler
func NewQueryHandler(client WorklogProvider) *QueryHandler {
	return &QueryHandler{
		client: client,
	}
}

// Handle получает worklog текущего пользователя за указанный день
func (h *QueryHandler) Handle(ctx context.Context, query Query) ([]entities.Worklog, error) {
	return h.client.GetWorklogs(ctx, query.issueKey)
}
