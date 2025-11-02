package getworklogs

type Query struct {
	issueKey string
}

func NewQueryUnsafe(issueKey string) Query {
	return Query{
		issueKey: issueKey,
	}
}
