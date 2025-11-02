package getcomments

import (
	"context"

	"github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/entities"
)

// CommentProvider интерфейс для получения комментариев
type CommentProvider interface {
	GetComments(ctx context.Context, issueKey string) ([]entities.Comment, error)
}

// QueryHandler представляет handler для получения комментариев
type QueryHandler struct {
	client CommentProvider
}

// NewQueryHandler создает новый handler
func NewQueryHandler(client CommentProvider) *QueryHandler {
	return &QueryHandler{
		client: client,
	}
}

// Handle выполняет запрос на получение комментариев для задачи
func (h *QueryHandler) Handle(ctx context.Context, query Query) ([]entities.Comment, error) {
	return h.client.GetComments(ctx, query.issueKey)
}
