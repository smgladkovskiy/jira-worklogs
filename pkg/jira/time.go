package jira

import (
	"fmt"
	"regexp"
	"strings"
)

// ParseTime парсит время в формате Jira (2h30m, 1h, 45m, 1d, 2w) в минуты
func ParseTime(timeStr string) int {
	// Парсим формат типа "2h30m", "1h", "45m", "1d", "2w"
	timeStr = strings.TrimSpace(timeStr)

	// Проверяем, есть ли размерность в строке
	re := regexp.MustCompile(`(\d+)([wdhm])`)
	matches := re.FindAllStringSubmatch(strings.ToLower(timeStr), -1)

	// Если нет совпадений с размерностью, пробуем распарсить как число и считаем часами
	if len(matches) == 0 {
		var value int
		if _, err := fmt.Sscanf(timeStr, "%d", &value); err == nil && value > 0 {
			return value * 60 // По умолчанию считаем часами
		}
		return 0
	}

	totalMinutes := 0
	for _, match := range matches {
		if len(match) != 3 {
			continue
		}

		var value int
		fmt.Sscanf(match[1], "%d", &value)

		switch match[2] {
		case "w":
			totalMinutes += value * 40 * 60 // 40 hours per week
		case "d":
			totalMinutes += value * 8 * 60 // 8 hours per day
		case "h":
			totalMinutes += value * 60
		case "m":
			totalMinutes += value
		}
	}

	return totalMinutes
}
