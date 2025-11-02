package jiraworklog

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	confirmWorklog "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/commands/confirm_worklog"
	createWorklog "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/commands/create_worklog"
	updateWorklog "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/commands/update_worklog"
	"github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/entities"
	collectTime "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/queries/collect_time"
	getComments "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/queries/get_comments"
	getIssues "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/queries/get_issues"
	getWorklogs "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/queries/get_worklogs"
	selectDate "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/queries/select_date"
	selectTasks "github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/queries/select_tasks"
	"github.com/smgladkovskiy/tasks/jiraWorklog/pkg/checker"
	"github.com/smgladkovskiy/tasks/jiraWorklog/pkg/jira"
	timeformat "github.com/smgladkovskiy/tasks/jiraWorklog/pkg/time_format"
)

// UseCase представляет бизнес-логику работы с worklog
type UseCase struct {
	checker.WithCheck

	timeFormatter *timeformat.TimeFormatter

	getIssuesQuery   *getIssues.QueryHandler
	getWorklogsQuery *getWorklogs.QueryHandler
	getCommentsQuery *getComments.QueryHandler
	selectDateQuery  *selectDate.QueryHandler
	selectTasksQuery *selectTasks.QueryHandler
	collectTimeQuery *collectTime.QueryHandler

	confirmWorklogsCmd   *confirmWorklog.CommandHandler
	createWorklogCommand *createWorklog.CommandHandler
	updateWorklogCommand *updateWorklog.CommandHandler
}

func (uc *UseCase) Run(ctx context.Context, authorEmail, authorName string) error {
	fmt.Println("=== Jira Worklog Tracker ===")
	fmt.Println()

	// Шаг 1: Получаем дату от пользователя
	date := uc.selectDateQuery.Handle()

	// Шаг 2: Получаем задачи
	fmt.Println("Получаю список задач из Jira...")
	issues, err := uc.getIssuesQuery.Handle(ctx, getIssues.NewQueryUnsafe(date))
	if err != nil {
		return fmt.Errorf("ошибка при получении задач: %w", err)
	}

	if len(issues) == 0 {
		fmt.Println("Не найдено задач, где вы были assignee сегодня.")
		return nil
	}

	fmt.Printf("Найдено задач: %d\n\n", len(issues))

	// Шаг 3: Анализируем активность
	fmt.Println("Анализирую вашу активность по задачам...")
	activities := uc.analyzeActivities(ctx, issues, date, authorEmail, authorName)

	// Подсчитываем и отображаем текущее залогированное время
	initialTotalMinutes := calculateTotalLoggedTime(activities)
	fmt.Printf("\n📊 Текущее залогированное время за день: %s\n", uc.timeFormatter.FormatTimeWithColor(initialTotalMinutes))

	// Шаг 4: Показываем задачи и даем выбрать
	selectedIndices := uc.selectTasksQuery.Handle(ctx, selectTasks.NewQueryUnsafe(activities))
	if len(selectedIndices) == 0 {
		fmt.Println("Не выбрано ни одной задачи.")
		return nil
	}

	// Шаг 5: Собираем отметки времени
	worklogs := uc.collectTimeQuery.Handle(ctx, collectTime.NewQueryUnsafe(activities, selectedIndices))
	if len(worklogs) == 0 {
		fmt.Println("Не введено ни одной временной отметки.")
		return nil
	}

	// Отображаем суммарное время
	totalMinutes := 0
	for _, timeStr := range worklogs {
		totalMinutes += jira.ParseTime(timeStr)
	}
	fmt.Printf("\n📊 Суммарное время за день: %s\n", timeformat.FormatTime(totalMinutes))

	// Шаг 6: Подтверждение и возможность изменить
	confirmed := uc.confirmWorklogsCmd.Handle(ctx, confirmWorklog.NewCommandUnsafe(worklogs, activities, initialTotalMinutes))
	if !confirmed {
		fmt.Println("Операция отменена.")
		return nil
	}

	// Шаг 7: Отправляем в Jira
	fmt.Println("\nОтправляю записи в Jira...")
	uc.submitWorklogs(ctx, worklogs, date, activities, initialTotalMinutes)

	return nil
}

// analyzeActivities анализирует активность пользователя по задачам за указанный день
func (uc *UseCase) analyzeActivities(ctx context.Context, issues []entities.Issue, date time.Time, authorEmail, authorName string) []entities.TaskActivity {
	activities := make([]entities.TaskActivity, 0, len(issues))

	for _, issue := range issues {
		activity := entities.TaskActivity{
			Issue:        issue,
			HasActivity:  false,
			Activities:   []string{},
			TodayWorklog: nil,
		}

		// Получаем существующий worklog за указанный день
		worklogs, _ := uc.getWorklogsQuery.Handle(ctx, getWorklogs.NewQueryUnsafe(issue.Key))

		// Ищем worklog текущего пользователя за указанный день
		for _, wl := range worklogs {
			started, err := time.Parse(timeformat.TimeLayout, wl.Started)
			if err != nil {
				continue
			}

			if started.Format(timeformat.DateFormat) == date.Format(timeformat.DateFormat) &&
				(wl.Author.EmailAddress == authorEmail || wl.Author.DisplayName == authorName) {
				activity.TodayWorklog = &wl
				break
			}
		}

		if activity.TodayWorklog != nil {
			activity.Activities = append(activity.Activities,
				fmt.Sprintf("⏱ Уже залогировано: %s", activity.TodayWorklog.TimeSpent))
		}

		// Проверяем изменения статуса
		if issue.Changelog != nil {
			for _, history := range issue.Changelog.Histories {
				created, err := time.Parse(timeformat.TimeLayout, history.Created)
				if err != nil {
					continue
				}

				if created.Format(timeformat.DateFormat) == date.Format(timeformat.DateFormat) {
					for _, item := range history.Items {
						if item.Field == "status" {
							activity.HasActivity = true
							activity.Activities = append(activity.Activities,
								fmt.Sprintf("Изменение статуса: %s → %s", item.FromString, item.ToString))
						}
						if item.Field == "assignee" {
							activity.Activities = append(activity.Activities,
								fmt.Sprintf("Изменение assignee: %s → %s", item.FromString, item.ToString))
						}
					}
				}
			}
		}

		// Проверяем комментарии
		comments, _ := uc.getCommentsQuery.Handle(ctx, getComments.NewQueryUnsafe(issue.Key))
		for _, comment := range comments {
			created, err := time.Parse(timeformat.TimeLayout, comment.Created)
			if err != nil {
				continue
			}

			if created.Format(timeformat.DateFormat) == date.Format(timeformat.DateFormat) &&
				(comment.Author.EmailAddress == authorEmail || comment.Author.DisplayName == authorName) {
				activity.HasActivity = true
				activity.Activities = append(activity.Activities,
					fmt.Sprintf("Комментарий в %s", created.Format("15:04")))
			}
		}

		// Если была активность или задача назначена на нас сейчас
		if activity.HasActivity || len(activity.Activities) > 0 {
			activities = append(activities, activity)
		} else {
			// Проверяем, была ли задача назначена на нас сегодня
			if issue.Changelog != nil {
				for _, history := range issue.Changelog.Histories {
					created, err := time.Parse(timeformat.TimeLayout, history.Created)
					if err != nil {
						continue
					}

					if created.After(date) {
						for _, item := range history.Items {
							if item.Field == "assignee" && (item.ToString == authorName || item.ToString == authorEmail) {
								activity.Activities = append(activity.Activities,
									"Задача была назначена на вас сегодня")
								activities = append(activities, activity)
								break
							}
						}
					}
				}
			}

			// Добавляем все задачи для выбора
			if len(activity.Activities) == 0 {
				activity.Activities = append(activity.Activities, "Вы назначены на задачу")
			}
			if len(activities) == 0 || activities[len(activities)-1].Issue.Key != issue.Key {
				activities = append(activities, activity)
			}
		}
	}

	// Сортируем по наличию активности
	sort.Slice(activities, func(i, j int) bool {
		if activities[i].HasActivity != activities[j].HasActivity {
			return activities[i].HasActivity
		}
		return activities[i].Issue.Key < activities[j].Issue.Key
	})

	return activities
}

// calculateTotalLoggedTime подсчитывает суммарное залогированное время за день по всем задачам
func calculateTotalLoggedTime(activities []entities.TaskActivity) int {
	totalMinutes := 0
	for _, activity := range activities {
		if activity.TodayWorklog != nil {
			totalMinutes += activity.TodayWorklog.TimeSpentSeconds / 60
		}
	}
	return totalMinutes
}

func (uc *UseCase) submitWorklogs(
	ctx context.Context,
	worklogs map[string]string,
	date time.Time,
	activities []entities.TaskActivity,
	initialTotalMinutes int,
) {
	// Подготавливаем submissions
	submissions := make([]entities.WorklogSubmission, 0, len(worklogs))
	for key, timeSpent := range worklogs {
		submissions = append(submissions, entities.WorklogSubmission{
			IssueKey:  key,
			TimeSpent: timeSpent,
		})
	}

	// Вычисляем новое суммарное время
	newTotalMinutes := confirmWorklog.CalculateNewTotalTime(initialTotalMinutes, submissions, activities)

	fmt.Println("\nОтправка записей:")
	fmt.Println(strings.Repeat("-", 60))

	// Отправляем worklogs
	successCount, failCount, _ := uc.createOrUpdateWorklogs(ctx, submissions, date, activities)

	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("Результат: %d успешно, %d ошибок\n", successCount, failCount)

	// Отображаем итоговое изменение суммарного времени только если были успешные операции
	if successCount > 0 {
		fmt.Println()
		fmt.Printf("📊 Суммарное время за день: %s → %s",
			uc.timeFormatter.FormatTimeWithColor(initialTotalMinutes),
			uc.timeFormatter.FormatTimeWithColor(newTotalMinutes))
		if newTotalMinutes != initialTotalMinutes {
			diff := newTotalMinutes - initialTotalMinutes
			fmt.Printf(" (%s)", timeformat.FormatTimeDifference(diff))
		}
		fmt.Println()
	}
}

// SubmitWorklogs отправляет worklog записи в Jira
func (uc *UseCase) createOrUpdateWorklogs(
	ctx context.Context,
	submissions []entities.WorklogSubmission,
	date time.Time,
	activities []entities.TaskActivity,
) (int, int, error) {
	// Формат времени для Jira API
	started := date.Format("2006-01-02T15:04:05.000-0700")

	// Создаем карту для быстрого поиска worklog по ключу задачи
	worklogMap := make(map[string]*entities.Worklog)
	for _, activity := range activities {
		if activity.TodayWorklog != nil {
			worklogMap[activity.Issue.Key] = activity.TodayWorklog
		}
	}

	// Счетчики успешных и неуспешных операций
	successCount := 0
	failCount := 0

	// Сортируем для предсказуемого порядка
	sort.Slice(submissions, func(i, j int) bool {
		return submissions[i].IssueKey < submissions[j].IssueKey
	})

	for _, submission := range submissions {
		var err error
		var operation string

		// Проверяем, есть ли существующий worklog
		if existingWorklog, exists := worklogMap[submission.IssueKey]; exists {
			// Обновляем существующий worklog
			operation = fmt.Sprintf("обновление %s → %s", existingWorklog.TimeSpent, submission.TimeSpent)
			err = uc.updateWorklogCommand.Handle(ctx, updateWorklog.NewCommandUnsafe(submission.IssueKey, existingWorklog.ID, submission.TimeSpent, started, ""))
		} else {
			// Создаем новый worklog
			operation = fmt.Sprintf("добавление %s", submission.TimeSpent)
			err = uc.createWorklogCommand.Handle(ctx, createWorklog.NewCommandUnsafe(submission.IssueKey, submission.TimeSpent, started, ""))
		}

		if err != nil {
			// Ограничиваем длину сообщения об ошибке
			errorMsg := err.Error()
			if len(errorMsg) > 80 {
				errorMsg = errorMsg[:77] + "..."
			}
			fmt.Printf("\r✗ %s: %s - %s\n", submission.IssueKey, operation, errorMsg)
			failCount++
		} else {
			fmt.Printf("\r✓ %s: %s\n", submission.IssueKey, operation)
			successCount++
		}
	}

	return successCount, failCount, nil
}
