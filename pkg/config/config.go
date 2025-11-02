package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func LoadConfig[T any](filepath string) (*T, error) {
	var cfg T

	yamlFile, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("reading YAML file error: %w", err)
	}

	// Replace placeholders with environment variables
	updatedConfigYAML := os.ExpandEnv(string(yamlFile))

	if err = yaml.Unmarshal([]byte(updatedConfigYAML), &cfg); err != nil {
		return nil, fmt.Errorf("unmarshalling YAML eror: %w", err)
	}

	return &cfg, nil
}
