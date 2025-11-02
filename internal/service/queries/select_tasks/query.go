package selecttasks

import "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/entities"

type Query struct {
	activities []entities.TaskActivity
}

func NewQueryUnsafe(activities []entities.TaskActivity) Query {
	return Query{
		activities: activities,
	}
}
