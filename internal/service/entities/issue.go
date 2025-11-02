package entities

// Issue представляет задачу Jira
type Issue struct {
	Key    string `json:"key"`
	Fields struct {
		Summary  string `json:"summary"`
		Assignee struct {
			DisplayName string `json:"displayName"`
		} `json:"assignee"`
		Status struct {
			Name string `json:"name"`
		} `json:"status"`
	} `json:"fields"`
	Changelog *struct {
		Histories []History `json:"histories"`
	} `json:"changelog,omitempty"`
}
