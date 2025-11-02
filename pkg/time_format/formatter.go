package timeformat

import (
	"fmt"
)

type TimeFormatter struct {
	DailyTargetMins int
	TargetTolerance int
}

func NewTimeFormatter(targetMis, tolerance int) *TimeFormatter {
	return &TimeFormatter{
		DailyTargetMins: targetMis,
		TargetTolerance: tolerance,
	}
}

// FormatTimeWithColor форматирует время с цветовым кодированием
func (uc *TimeFormatter) FormatTimeWithColor(minutes int) string {
	formattedTime := FormatTime(minutes)

	// Определяем цвет в зависимости от отклонения от норматива
	var color string
	if minutes < uc.DailyTargetMins-uc.TargetTolerance || minutes > uc.DailyTargetMins+uc.TargetTolerance {
		// Меньше норматива минус допуск или больше норматива плюс допуск - красный
		color = ColorRed
	} else {
		// В пределах норматива плюс-минус допуск - зелёный
		color = ColorGreen
	}

	// Добавляем подсказку о цели если времени не хватает
	hint := ""
	if minutes < uc.DailyTargetMins-uc.TargetTolerance {
		targetFormatted := FormatTime(uc.DailyTargetMins)
		hint = fmt.Sprintf(" (цель: %s)", targetFormatted)
	} else if minutes > uc.DailyTargetMins+uc.TargetTolerance {
		targetFormatted := FormatTime(uc.DailyTargetMins)
		hint = fmt.Sprintf(" (норматив: %s)", targetFormatted)
	}

	return fmt.Sprintf("%s%s%s%s", color, formattedTime, ColorReset, hint)
}

// FormatTime форматирует минуты в строку (1h30m, 2h, 45m)
func FormatTime(minutes int) string {
	if minutes == 0 {
		return "0m"
	}

	hours := minutes / 60
	mins := minutes % 60

	if hours > 0 && mins > 0 {
		return fmt.Sprintf("%dh%dm", hours, mins)
	} else if hours > 0 {
		return fmt.Sprintf("%dh", hours)
	}
	return fmt.Sprintf("%dm", mins)
}

// FormatTimeDifference форматирует разницу во времени с цветовым кодированием
func FormatTimeDifference(diff int) string {
	diffColor := ColorGray
	if diff > 0 {
		diffColor = ColorGreen
	} else if diff < 0 {
		diffColor = ColorRed
	}

	return fmt.Sprintf("%s%+d мин%s", diffColor, diff, ColorReset)
}
