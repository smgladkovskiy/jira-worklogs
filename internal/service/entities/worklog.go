package entities

// Worklog представляет существующую запись worklog из Jira
type Worklog struct {
	ID     string `json:"id"`
	Author struct {
		DisplayName  string `json:"displayName"`
		EmailAddress string `json:"emailAddress"`
	} `json:"author"`
	TimeSpent        string `json:"timeSpent"`
	TimeSpentSeconds int    `json:"timeSpentSeconds"`
	Started          string `json:"started"`
	Comment          string `json:"comment,omitempty"`
}

// WorklogSubmission представляет данные для отправки worklog
type WorklogSubmission struct {
	IssueKey  string
	TimeSpent string
}
