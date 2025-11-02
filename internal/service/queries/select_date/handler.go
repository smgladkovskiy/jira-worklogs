package selectdate

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"time"

	timeFormat "github.com/smgladkovskiy/tasks/jiraWorklog/pkg/time_format"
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

func (h *QueryHandler) Handle() time.Time {
	tn := time.Now()

	fmt.Fprintf(h.writer, "Введите дату для отслеживания активности (формат: %s)\n", timeFormat.DateFormat)
	fmt.Fprintf(h.writer, "Или нажмите [Enter] для использования текущей даты (%s): ", tn.Format(timeFormat.DateFormat))

	scanner := bufio.NewScanner(h.reader)
	scanner.Scan()

	input := strings.TrimSpace(scanner.Text())

	// Если пользователь ничего не ввел, используем текущую дату
	if input == "" {
		return tn
	}

	// Валидируем введенную дату
	date, err := time.Parse(timeFormat.DateFormat, input)
	if err != nil {
		fmt.Fprintf(h.writer, "⚠️  Неверный формат даты. Используется текущая дата: %s\n", tn.Format(timeFormat.DateFormat))

		return tn
	}

	fmt.Fprintf(h.writer, "Дата: %s\n\n", date)

	return date
}
