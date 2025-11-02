package entities

// Comment представляет комментарий
type Comment struct {
	Author struct {
		DisplayName  string `json:"displayName"`
		EmailAddress string `json:"emailAddress"`
	} `json:"author"`
	Created string `json:"created"`
	Body    string `json:"body"`
}
