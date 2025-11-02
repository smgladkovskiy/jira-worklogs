package confirmworklog

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/entities"
	"github.com/smgladkovskiy/tasks/jiraWorklog/pkg/jira"
	timeformat "github.com/smgladkovskiy/tasks/jiraWorklog/pkg/time_format"
)

type CommandHandler struct {
	reader        io.Reader
	writer        io.Writer
	timeFormatter *timeformat.TimeFormatter
}

func NewCommandHandler(reader io.Reader, writer io.Writer, timeFormatter *timeformat.TimeFormatter) *CommandHandler {
	return &CommandHandler{
		reader:        reader,
		writer:        writer,
		timeFormatter: timeFormatter,
	}
}

// Handle показывает worklog для подтверждения и позволяет редактировать
func (h *CommandHandler) Handle(_ context.Context, cmd Command) bool {
	for {
		fmt.Fprintln(h.writer, "\n=== Подтверждение записей ===")
		fmt.Fprintln(h.writer)

		// Собираем список задач для отображения
		issueKeys := make([]string, 0, len(cmd.worklogs))
		for key := range cmd.worklogs {
			issueKeys = append(issueKeys, key)
		}
		sort.Strings(issueKeys)

		// Подготавливаем submissions для вычисления нового времени
		submissions := make([]entities.WorklogSubmission, 0, len(cmd.worklogs))
		for key, timeSpent := range cmd.worklogs {
			submissions = append(submissions, entities.WorklogSubmission{
				IssueKey:  key,
				TimeSpent: timeSpent,
			})
		}

		newTotalMinutes := CalculateNewTotalTime(cmd.initialTotalMinutes, submissions, cmd.activities)

		for i, key := range issueKeys {
			timeStr := cmd.worklogs[key]
			minutes := jira.ParseTime(timeStr)

			// Находим активность для этой задачи
			activity := GetActivityByIssueKey(cmd.activities, key)
			if activity == nil {
				continue
			}

			summary := activity.Issue.Fields.Summary
			existingMinutes := 0
			if activity.TodayWorklog != nil {
				existingMinutes = activity.TodayWorklog.TimeSpentSeconds / 60
			}

			fmt.Fprintf(h.writer, "%d. %s - %s\n", i+1, key, summary)
			if existingMinutes > 0 {
				diff := minutes - existingMinutes
				fmt.Fprintf(h.writer, "   Время: %s → %s (%s)\n",
					timeformat.FormatTime(existingMinutes),
					timeStr,
					timeformat.FormatTimeDifference(diff))
			} else {
				fmt.Fprintf(h.writer, "   Время: %s\n", timeStr)
			}
		}

		fmt.Fprintf(h.writer, "\n📊 Суммарное время за день: %s → %s",
			h.timeFormatter.FormatTimeWithColor(cmd.initialTotalMinutes),
			h.timeFormatter.FormatTimeWithColor(newTotalMinutes))
		if newTotalMinutes != cmd.initialTotalMinutes {
			diff := newTotalMinutes - cmd.initialTotalMinutes
			fmt.Fprintf(h.writer, " (%s)", timeformat.FormatTimeDifference(diff))
		}
		fmt.Fprintln(h.writer)

		fmt.Fprintln(h.writer, "\nВыберите действие:")
		fmt.Fprintln(h.writer, "  [Enter] - Подтвердить и отправить")
		fmt.Fprintln(h.writer, "  [номер] - Изменить время для задачи (например: 1)")
		fmt.Fprintln(h.writer, "  [q] - Отменить")
		fmt.Fprint(h.writer, "> ")

		scanner := bufio.NewScanner(h.reader)
		scanner.Scan()
		input := strings.TrimSpace(scanner.Text())

		if input == "" {
			return true
		}

		if input == "q" || input == "Q" {
			return false
		}

		var num int
		if _, err := fmt.Sscanf(input, "%d", &num); err == nil {
			if num > 0 && num <= len(issueKeys) {
				key := issueKeys[num-1]
				fmt.Fprintf(h.writer, "Текущее время: %s\n", cmd.worklogs[key])
				fmt.Fprint(h.writer, "Введите новое время (или Enter для пропуска): ")

				scanner.Scan()
				newTime := strings.TrimSpace(scanner.Text())

				if newTime != "" && jira.ParseTime(newTime) > 0 {
					cmd.worklogs[key] = newTime
					fmt.Fprintln(h.writer, "  ✓ Обновлено")
				}
			}
		}
	}
}

// CalculateNewTotalTime вычисляет новое суммарное время после применения worklog
func CalculateNewTotalTime(
	initialTotalMinutes int,
	submissions []entities.WorklogSubmission,
	activities []entities.TaskActivity,
) int {
	// Создаем карту для быстрого поиска worklog по ключу задачи
	worklogMap := make(map[string]*entities.Worklog)
	for _, activity := range activities {
		if activity.TodayWorklog != nil {
			worklogMap[activity.Issue.Key] = activity.TodayWorklog
		}
	}

	newTotalMinutes := initialTotalMinutes
	for _, submission := range submissions {
		minutes := jira.ParseTime(submission.TimeSpent)
		if existingWorklog, exists := worklogMap[submission.IssueKey]; exists {
			// Заменяем существующее время на новое
			existingMinutes := existingWorklog.TimeSpentSeconds / 60
			newTotalMinutes = newTotalMinutes - existingMinutes + minutes
		} else {
			// Добавляем новое время
			newTotalMinutes += minutes
		}
	}

	return newTotalMinutes
}

// GetActivityByIssueKey находит активность по ключу задачи
func GetActivityByIssueKey(activities []entities.TaskActivity, issueKey string) *entities.TaskActivity {
	for _, activity := range activities {
		if activity.Issue.Key == issueKey {
			return &activity
		}
	}
	return nil
}
