package updateworklog

import "context"

// WorklogUpdater интерфейс для обновления worklog записей
type WorklogUpdater interface {
	UpdateWorklog(ctx context.Context, issueKey string, worklogID string, timeSpent string, started string, comment string) error
}

// CommandHandler представляет handler для обновления worklog
type CommandHandler struct {
	client WorklogUpdater
}

// NewCommandHandler создает новый handler
func NewCommandHandler(client WorklogUpdater) *CommandHandler {
	return &CommandHandler{
		client: client,
	}
}

// Handle выполняет команду обновления worklog
func (h *CommandHandler) Handle(ctx context.Context, cmd Command) error {
	return h.client.UpdateWorklog(ctx, cmd.issueKey, cmd.worklogID, cmd.timeSpent, cmd.started, cmd.comment)
}
