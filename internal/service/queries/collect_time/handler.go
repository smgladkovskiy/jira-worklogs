package collecttime

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/smgladkovskiy/tasks/jiraWorklog/pkg/jira"
	timeformat "github.com/smgladkovskiy/tasks/jiraWorklog/pkg/time_format"
)

type QueryHandler struct {
	reader io.Reader
	writer io.Writer
}

func NewQueryHandler(reader io.Reader, writer io.Writer) *QueryHandler {
	return &QueryHandler{
		reader: reader,
		writer: writer,
	}
}

// Handle собирает информацию о затраченном времени для выбранных задач
func (h *QueryHandler) Handle(_ context.Context, query Query) map[string]string {
	worklogs := make(map[string]string)

	fmt.Fprintln(h.writer, "\n=== Ввод времени по задачам ===")
	fmt.Fprintln(h.writer)

	for _, idx := range query.selectedIndices {
		activity := query.activities[idx]
		fmt.Fprintf(h.writer, "\n%s - %s\n", activity.Issue.Key, activity.Issue.Fields.Summary)

		// Если есть существующий worklog, показываем его
		existingMinutes := 0
		if activity.TodayWorklog != nil {
			existingMinutes = activity.TodayWorklog.TimeSpentSeconds / 60
			fmt.Fprintf(h.writer, "⚠️  Уже залогировано: %s (ID: %s)\n",
				activity.TodayWorklog.TimeSpent,
				activity.TodayWorklog.ID)
			fmt.Fprintln(h.writer, "   Новое значение ЗАМЕНИТ существующую запись!")
		}

		fmt.Fprint(h.writer, "Введите затраченное время (например, 2h30m, 1h, 45m, или просто 2 для 2 часов): ")

		scanner := bufio.NewScanner(h.reader)
		scanner.Scan()
		timeStr := strings.TrimSpace(scanner.Text())

		if timeStr == "" {
			continue
		}

		// Валидируем формат
		minutes := jira.ParseTime(timeStr)
		if minutes > 0 {
			worklogs[activity.Issue.Key] = timeStr

			// Отображаем введенное значение с цветовым кодированием изменения
			if existingMinutes > 0 {
				diff := minutes - existingMinutes
				fmt.Fprintf(h.writer, "  ✓ Записано: %s → %s (%s)\n",
					timeformat.FormatTime(existingMinutes),
					timeStr,
					timeformat.FormatTimeDifference(diff))
			} else {
				fmt.Fprintf(h.writer, "  ✓ Записано: %s\n", timeStr)
			}
		} else {
			fmt.Fprintln(h.writer, "  ✗ Неверный формат, задача пропущена")
		}
	}

	return worklogs
}
