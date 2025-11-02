package selecttasks

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"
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

// Handle отображает задачи и позволяет пользователю выбрать нужные
func (h *QueryHandler) Handle(_ context.Context, query Query) []int {
	fmt.Fprintln(h.writer, "\n=== Задачи с вашей активностью ===")
	fmt.Fprintln(h.writer)

	for i, activity := range query.activities {
		marker := "○"
		if activity.HasActivity {
			marker = "●"
		}

		fmt.Fprintf(h.writer, "%s %d. %s - %s\n", marker, i+1, activity.Issue.Key, activity.Issue.Fields.Summary)
		fmt.Fprintf(h.writer, "   Статус: %s\n", activity.Issue.Fields.Status.Name)

		if len(activity.Activities) > 0 {
			fmt.Fprintln(h.writer, "   Активность:")
			for _, act := range activity.Activities {
				fmt.Fprintf(h.writer, "     - %s\n", act)
			}
		}
		fmt.Fprintln(h.writer)
	}

	fmt.Fprintln(h.writer, "Введите номера задач через пробел или запятую (например: 1 3 5 или 1,3,5):")
	fmt.Fprint(h.writer, "> ")

	scanner := bufio.NewScanner(h.reader)
	scanner.Scan()
	input := scanner.Text()

	// Парсим ввод
	input = strings.ReplaceAll(input, ",", " ")
	parts := strings.Fields(input)

	indices := make([]int, 0, len(parts))
	for _, part := range parts {
		var num int
		if _, err := fmt.Sscanf(part, "%d", &num); err == nil {
			if num > 0 && num <= len(query.activities) {
				indices = append(indices, num-1)
			}
		}
	}

	return indices
}
