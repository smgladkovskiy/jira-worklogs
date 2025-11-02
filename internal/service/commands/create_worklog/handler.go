package createworklog

import "context"

// WorklogCreator интерфейс для создания worklog записей
type WorklogCreator interface {
	CreateWorklog(ctx context.Context, issueKey string, timeSpent string, started string, comment string) error
}

// CommandHandler представляет handler для создания worklog
type CommandHandler struct {
	client WorklogCreator
}

// NewCommandHandler создает новый handler
func NewCommandHandler(client WorklogCreator) *CommandHandler {
	return &CommandHandler{
		client: client,
	}
}

// Handle выполняет команду создания worklog
func (h *CommandHandler) Handle(ctx context.Context, cmd Command) error {
	return h.client.CreateWorklog(ctx, cmd.issueKey, cmd.timeSpent, cmd.started, cmd.comment)
}
