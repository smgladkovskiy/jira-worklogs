package jira

import "time"

// Config хранит настройки подключения к Jira
type Config struct {
	URL            string        `yaml:"url"`
	Email          string        `yaml:"email"`
	APIToken       string        `yaml:"api_token"`
	Password       string        `yaml:"password"` // Для self-hosted Jira
	Username       string        `yaml:"username"`
	APIVersion     string        `yaml:"api_version"`     // "2" или "3", по умолчанию "2"
	RequestTimeout time.Duration `yaml:"request_timeout"` // Таймаут для запросов к Jira API
}
