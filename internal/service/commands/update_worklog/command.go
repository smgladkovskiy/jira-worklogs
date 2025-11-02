package updateworklog

type Command struct {
	issueKey, worklogID, timeSpent, started, comment string
}

func NewCommandUnsafe(issueKey, worklogID, timeSpent, started, comment string) Command {
	return Command{
		issueKey:  issueKey,
		worklogID: worklogID,
		timeSpent: timeSpent,
		started:   started,
		comment:   comment,
	}
}
