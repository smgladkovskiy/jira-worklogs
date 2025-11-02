package entities

// TaskActivity хранит информацию об активности по задаче
type TaskActivity struct {
	Issue        Issue
	HasActivity  bool
	Activities   []string
	TodayWorklog *Worklog // Существующий worklog за сегодня (если есть)
}
