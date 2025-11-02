package jira

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/smgladkovskiy/tasks/jiraWorklog/internal/service/entities"
)

// Client представляет клиент для работы с Jira API
type Client struct {
	config     *Config
	httpClient *http.Client
}

// NewClient создает новый Jira клиент
func NewClient(cfg *Config) (*Client, error) {
	if cfg.URL == "" || cfg.Email == "" {
		return nil, fmt.Errorf(`необходимо установить переменные окружения:
  JIRA_URL - URL вашего Jira сервера
  JIRA_EMAIL - ваш email в Jira

Для Atlassian Cloud:
  JIRA_API_TOKEN - API токен (создайте на https://id.atlassian.com/manage/api-tokens)

Для self-hosted Jira:
  JIRA_PASSWORD - ваш пароль

Дополнительно:
  JIRA_USERNAME - ваш username (опционально, по умолчанию используется email)
  JIRA_API_VERSION - версия API (2 или 3, по умолчанию 2)
  JIRA_REQUEST_TIMEOUT - таймаут запросов в секундах (по умолчанию 30)
  JIRA_DAILY_TARGET_MINS - целевое количество минут в день (по умолчанию 480 - 8 часов)
  JIRA_TARGET_TOLERANCE - допустимое отклонение в минутах (по умолчанию 30)`)
	}

	// Проверяем, что установлен хотя бы один способ аутентификации
	if cfg.APIToken == "" && cfg.Password == "" {
		return nil, fmt.Errorf("необходимо установить JIRA_API_TOKEN (для Cloud) или JIRA_PASSWORD (для self-hosted)")
	}

	if cfg.Username == "" {
		cfg.Username = cfg.Email
	}

	if cfg.APIVersion == "" {
		cfg.APIVersion = "2" // По умолчанию используем API v2 для совместимости с self-hosted
	}

	// Устанавливаем таймаут запросов
	timeoutStr := os.Getenv("JIRA_REQUEST_TIMEOUT")
	if timeoutStr != "" {
		var timeoutSeconds int
		if _, err := fmt.Sscanf(timeoutStr, "%d", &timeoutSeconds); err == nil && timeoutSeconds > 0 {
			cfg.RequestTimeout = time.Duration(timeoutSeconds) * time.Second
		}
	}
	if cfg.RequestTimeout == 0 {
		cfg.RequestTimeout = 30 * time.Second // По умолчанию 30 секунд
	}

	return &Client{
		config:     cfg,
		httpClient: &http.Client{Timeout: cfg.RequestTimeout},
	}, nil
}

// makeRequest выполняет HTTP запрос к Jira API
func (c *Client) makeRequest(ctx context.Context, method, endpoint string, body io.Reader) (*http.Response, error) {
	url := strings.TrimRight(c.config.URL, "/") + endpoint
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, err
	}

	// Для self-hosted Jira используем username + password
	// Для Cloud используем email + API token
	if c.config.Password != "" {
		req.SetBasicAuth(c.config.Username, c.config.Password)
	} else {
		req.SetBasicAuth(c.config.Email, c.config.APIToken)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	return c.httpClient.Do(req)
}

// SearchIssues ищет задачи по JQL запросу
func (c *Client) SearchIssues(ctx context.Context, jql string, maxResults int) ([]entities.Issue, error) {
	endpoint := fmt.Sprintf("/rest/api/%s/search?jql=%s&expand=changelog&maxResults=%d",
		c.config.APIVersion,
		strings.ReplaceAll(jql, " ", "%20"),
		maxResults)

	resp, err := c.makeRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Jira API вернул статус %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var searchResp struct {
		Issues []entities.Issue `json:"issues"`
		Total  int              `json:"total"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&searchResp); err != nil {
		return nil, err
	}

	return searchResp.Issues, nil
}

// GetComments получает комментарии для задачи
func (c *Client) GetComments(ctx context.Context, issueKey string) ([]entities.Comment, error) {
	endpoint := fmt.Sprintf("/rest/api/%s/issue/%s/comment", c.config.APIVersion, issueKey)

	resp, err := c.makeRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, nil
	}

	var commentsResp struct {
		Comments []entities.Comment `json:"comments"`
	}

	if err = json.NewDecoder(resp.Body).Decode(&commentsResp); err != nil {
		return nil, err
	}

	return commentsResp.Comments, nil
}

// GetWorklogs получает worklog записи для задачи
func (c *Client) GetWorklogs(ctx context.Context, issueKey string) ([]entities.Worklog, error) {
	endpoint := fmt.Sprintf("/rest/api/%s/issue/%s/worklog", c.config.APIVersion, issueKey)

	resp, err := c.makeRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, nil
	}

	var worklogsResp struct {
		Worklogs []entities.Worklog `json:"worklogs"`
	}

	if err = json.NewDecoder(resp.Body).Decode(&worklogsResp); err != nil {
		return nil, err
	}

	return worklogsResp.Worklogs, nil
}

// CreateWorklog создает новую worklog запись
func (c *Client) CreateWorklog(ctx context.Context, issueKey string, timeSpent string, started string, comment string) error {
	endpoint := fmt.Sprintf("/rest/api/%s/issue/%s/worklog", c.config.APIVersion, issueKey)

	entry := map[string]string{
		"timeSpent": timeSpent,
		"started":   started,
	}
	if comment != "" {
		entry["comment"] = comment
	}

	jsonData, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("не удалось сформировать запрос: %w", err)
	}

	resp, err := c.makeRequest(ctx, "POST", endpoint, strings.NewReader(string(jsonData)))
	if err != nil {
		return fmt.Errorf("таймаут или ошибка соединения: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		errorMsg := string(bodyBytes)

		// Пытаемся извлечь сообщение об ошибке из JSON
		var errorResp map[string]interface{}
		if json.Unmarshal(bodyBytes, &errorResp) == nil {
			if errMsgs, ok := errorResp["errorMessages"].([]interface{}); ok && len(errMsgs) > 0 {
				errorMsg = fmt.Sprintf("%v", errMsgs[0])
			} else if errMap, ok := errorResp["errors"].(map[string]interface{}); ok {
				for key, val := range errMap {
					errorMsg = fmt.Sprintf("%s: %v", key, val)
					break
				}
			}
		}

		return fmt.Errorf("ошибка %d: %s", resp.StatusCode, errorMsg)
	}

	return nil
}

// UpdateWorklog обновляет существующую worklog запись
func (c *Client) UpdateWorklog(ctx context.Context, issueKey string, worklogID string, timeSpent string, started string, comment string) error {
	endpoint := fmt.Sprintf("/rest/api/%s/issue/%s/worklog/%s", c.config.APIVersion, issueKey, worklogID)

	entry := map[string]string{
		"timeSpent": timeSpent,
		"started":   started,
	}
	if comment != "" {
		entry["comment"] = comment
	}

	jsonData, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("не удалось сформировать запрос: %w", err)
	}

	resp, err := c.makeRequest(ctx, "PUT", endpoint, strings.NewReader(string(jsonData)))
	if err != nil {
		return fmt.Errorf("таймаут или ошибка соединения: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		errorMsg := string(bodyBytes)

		// Пытаемся извлечь сообщение об ошибке из JSON
		var errorResp map[string]interface{}
		if json.Unmarshal(bodyBytes, &errorResp) == nil {
			if errMsgs, ok := errorResp["errorMessages"].([]interface{}); ok && len(errMsgs) > 0 {
				errorMsg = fmt.Sprintf("%v", errMsgs[0])
			} else if errMap, ok := errorResp["errors"].(map[string]interface{}); ok {
				for key, val := range errMap {
					errorMsg = fmt.Sprintf("%s: %v", key, val)
					break
				}
			}
		}

		return fmt.Errorf("ошибка %d: %s", resp.StatusCode, errorMsg)
	}

	return nil
}
