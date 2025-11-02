package confirmworklog

import "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/entities"

type Command struct {
	worklogs            map[string]string
	activities          []entities.TaskActivity
	initialTotalMinutes int
}

func NewCommandUnsafe(
	worklogs map[string]string,
	activities []entities.TaskActivity,
	initialTotalMinutes int,
) Command {
	return Command{
		worklogs:            worklogs,
		activities:          activities,
		initialTotalMinutes: initialTotalMinutes,
	}
}
