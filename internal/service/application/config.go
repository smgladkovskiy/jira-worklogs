package application

import (
	"fmt"

	"github.com/smgladkovskiy/tasks/jiraWorklog/pkg/config"
	"github.com/smgladkovskiy/tasks/jiraWorklog/pkg/jira"
)

const (
	DefaultDailyTargetMins = 480 // 8 часов по умолчанию
	TargetTolerance        = 30  // допустимое отклонение в минутах
)

type Config struct {
	Jira *jira.Config `yaml:"jira"`

	// Целевое количество минут в день
	// TODO перенести в time.Duration
	DailyTargetMins int `yaml:"daily_target_mins"`
	// Допустимое отклонение в минутах
	// TODO перенести в time.Duration
	TargetTolerance int `yaml:"target_tolerance"`
}

// NewConfig создает новый загрузчик конфигурации
func NewConfig(path string) (*Config, error) {
	cfg, err := config.LoadConfig[Config](path)
	if err != nil {
		return nil, fmt.Errorf("loading config error: %w", err)
	}

	if cfg.DailyTargetMins == 0 {
		cfg.DailyTargetMins = DefaultDailyTargetMins
	}

	if cfg.TargetTolerance == 0 {
		cfg.TargetTolerance = TargetTolerance
	}

	return cfg, nil
}
