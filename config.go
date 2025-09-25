package main

import (
	"fmt"
	"os"
)

type Config struct {
	JiraURL    string
	APIKey     string
	Email      string
	ProjectKey string
}

func getConfig() (*Config, error) {
	config := &Config{
		JiraURL:    os.Getenv("JIRA_URL"),
		APIKey:     os.Getenv("JIRA_API_KEY"),
		Email:      os.Getenv("JIRA_EMAIL"),
		ProjectKey: os.Getenv("JIRA_PROJECT_KEY"),
	}

	if config.JiraURL == "" || config.APIKey == "" || config.Email == "" || config.ProjectKey == "" {
		return nil, fmt.Errorf("missing required environment variables: JIRA_URL, JIRA_API_KEY, JIRA_EMAIL, JIRA_PROJECT_KEY")
	}

	if err := validateJiraURL(config.JiraURL); err != nil {
		return nil, fmt.Errorf("invalid JIRA_URL: %v", err)
	}

	return config, nil
}
