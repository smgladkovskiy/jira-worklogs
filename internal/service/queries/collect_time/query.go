package collecttime

import "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/entities"

type Query struct {
	activities      []entities.TaskActivity
	selectedIndices []int
}

func NewQueryUnsafe(activities []entities.TaskActivity, selectedIndices []int) Query {
	return Query{
		activities:      activities,
		selectedIndices: selectedIndices,
	}
}
