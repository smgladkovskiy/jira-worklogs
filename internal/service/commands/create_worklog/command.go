package createworklog

type Command struct {
	issueKey, timeSpent, started, comment string
}

func NewCommandUnsafe(issueKey, timeSpent, started, comment string) Command {
	return Command{
		issueKey:  issueKey,
		timeSpent: timeSpent,
		started:   started,
		comment:   comment,
	}
}
