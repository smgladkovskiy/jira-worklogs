package jiraworklog

import (
	confirmworklog "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/commands/confirm_worklog"
	createworklog "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/commands/create_worklog"
	updateworklog "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/commands/update_worklog"
	collecttime "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/queries/collect_time"
	getcomments "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/queries/get_comments"
	getissues "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/queries/get_issues"
	getworklogs "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/queries/get_worklogs"
	selectdate "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/queries/select_date"
	selecttasks "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/queries/select_tasks"
	usecase "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/usecases"
	timeformat "github.com/smgladkovskiy/tasks/jiraWorklog/pkg/time_format"
)

func WithTimeFormatter(tf *timeformat.TimeFormatter) usecase.Configuration[*UseCase] {
	return func(uc *UseCase) error {
		if tf == nil {
			return usecase.InitError("jiraWorklog", "timeFormatter")
		}

		uc.timeFormatter = tf

		return nil
	}
}

func WithGetIssuesQuery(query *getissues.QueryHandler) usecase.Configuration[*UseCase] {
	return func(uc *UseCase) error {
		if query == nil {
			return usecase.InitError("jiraWorklog", "getIssuesQuery")
		}

		uc.getIssuesQuery = query

		return nil
	}
}

func WithGetWorklogsQuery(query *getworklogs.QueryHandler) usecase.Configuration[*UseCase] {
	return func(uc *UseCase) error {
		if query == nil {
			return usecase.InitError("jiraWorklog", "getWorklogsQuery")
		}

		uc.getWorklogsQuery = query

		return nil
	}
}

func WithGetCommentsQuery(query *getcomments.QueryHandler) usecase.Configuration[*UseCase] {
	return func(uc *UseCase) error {
		if query == nil {
			return usecase.InitError("jiraWorklog", "getCommentsQuery")
		}

		uc.getCommentsQuery = query

		return nil
	}
}

func WithSelectDateQuery(query *selectdate.QueryHandler) usecase.Configuration[*UseCase] {
	return func(uc *UseCase) error {
		if query == nil {
			return usecase.InitError("jiraWorklog", "selectDateQuery")
		}

		uc.selectDateQuery = query

		return nil
	}
}

func WithSelectTasksQuery(query *selecttasks.QueryHandler) usecase.Configuration[*UseCase] {
	return func(uc *UseCase) error {
		if query == nil {
			return usecase.InitError("jiraWorklog", "selectTasksQuery")
		}

		uc.selectTasksQuery = query

		return nil
	}
}

func WithCollectTimeQuery(query *collecttime.QueryHandler) usecase.Configuration[*UseCase] {
	return func(uc *UseCase) error {
		if query == nil {
			return usecase.InitError("jiraWorklog", "collectTimeQuery")
		}

		uc.collectTimeQuery = query

		return nil
	}
}

func WithConfirmWorklogsCommand(cmd *confirmworklog.CommandHandler) usecase.Configuration[*UseCase] {
	return func(uc *UseCase) error {
		if cmd == nil {
			return usecase.InitError("jiraWorklog", "confirmWorklogCommand")
		}

		uc.confirmWorklogsCmd = cmd

		return nil
	}
}

func WithCreateWorklogCommand(cmd *createworklog.CommandHandler) usecase.Configuration[*UseCase] {
	return func(uc *UseCase) error {
		if cmd == nil {
			return usecase.InitError("jiraWorklog", "createWorklogCommand")
		}

		uc.createWorklogCommand = cmd

		return nil
	}
}

func WithUpdateWorklogCommand(cmd *updateworklog.CommandHandler) usecase.Configuration[*UseCase] {
	return func(uc *UseCase) error {
		if cmd == nil {
			return usecase.InitError("jiraWorklog", "updateWorklogCommand")
		}

		uc.updateWorklogCommand = cmd

		return nil
	}
}
