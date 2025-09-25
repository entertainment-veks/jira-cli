package main

import (
	"os"
	"testing"
)

func TestGetConfig(t *testing.T) {
	// Save original env vars
	origJiraURL := os.Getenv("JIRA_URL")
	origAPIKey := os.Getenv("JIRA_API_KEY")
	origEmail := os.Getenv("JIRA_EMAIL")
	origProjectKey := os.Getenv("JIRA_PROJECT_KEY")

	// Clean up after test
	defer func() {
		os.Setenv("JIRA_URL", origJiraURL)
		os.Setenv("JIRA_API_KEY", origAPIKey)
		os.Setenv("JIRA_EMAIL", origEmail)
		os.Setenv("JIRA_PROJECT_KEY", origProjectKey)
	}()

	tests := []struct {
		name      string
		envVars   map[string]string
		wantError bool
	}{
		{
			name: "All valid env vars",
			envVars: map[string]string{
				"JIRA_URL":         "https://company.atlassian.net",
				"JIRA_API_KEY":     "valid-api-key",
				"JIRA_EMAIL":       "user@company.com",
				"JIRA_PROJECT_KEY": "PROJ",
			},
			wantError: false,
		},
		{
			name: "Missing JIRA_URL",
			envVars: map[string]string{
				"JIRA_API_KEY":     "valid-api-key",
				"JIRA_EMAIL":       "user@company.com",
				"JIRA_PROJECT_KEY": "PROJ",
			},
			wantError: true,
		},
		{
			name: "Missing JIRA_API_KEY",
			envVars: map[string]string{
				"JIRA_URL":         "https://company.atlassian.net",
				"JIRA_EMAIL":       "user@company.com",
				"JIRA_PROJECT_KEY": "PROJ",
			},
			wantError: true,
		},
		{
			name: "Missing JIRA_EMAIL",
			envVars: map[string]string{
				"JIRA_URL":         "https://company.atlassian.net",
				"JIRA_API_KEY":     "valid-api-key",
				"JIRA_PROJECT_KEY": "PROJ",
			},
			wantError: true,
		},
		{
			name: "Missing JIRA_PROJECT_KEY",
			envVars: map[string]string{
				"JIRA_URL":     "https://company.atlassian.net",
				"JIRA_API_KEY": "valid-api-key",
				"JIRA_EMAIL":   "user@company.com",
			},
			wantError: true,
		},
		{
			name: "Invalid JIRA_URL",
			envVars: map[string]string{
				"JIRA_URL":         "invalid-url",
				"JIRA_API_KEY":     "valid-api-key",
				"JIRA_EMAIL":       "user@company.com",
				"JIRA_PROJECT_KEY": "PROJ",
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear all env vars first
			os.Unsetenv("JIRA_URL")
			os.Unsetenv("JIRA_API_KEY")
			os.Unsetenv("JIRA_EMAIL")
			os.Unsetenv("JIRA_PROJECT_KEY")

			// Set test env vars
			for key, value := range tt.envVars {
				os.Setenv(key, value)
			}

			config, err := getConfig()

			if (err != nil) != tt.wantError {
				t.Errorf("getConfig() error = %v, wantError %v", err, tt.wantError)
				return
			}

			if !tt.wantError && config != nil {
				// Verify config values match env vars
				if config.JiraURL != tt.envVars["JIRA_URL"] {
					t.Errorf("getConfig().JiraURL = %v, want %v", config.JiraURL, tt.envVars["JIRA_URL"])
				}
				if config.APIKey != tt.envVars["JIRA_API_KEY"] {
					t.Errorf("getConfig().APIKey = %v, want %v", config.APIKey, tt.envVars["JIRA_API_KEY"])
				}
				if config.Email != tt.envVars["JIRA_EMAIL"] {
					t.Errorf("getConfig().Email = %v, want %v", config.Email, tt.envVars["JIRA_EMAIL"])
				}
				if config.ProjectKey != tt.envVars["JIRA_PROJECT_KEY"] {
					t.Errorf("getConfig().ProjectKey = %v, want %v", config.ProjectKey, tt.envVars["JIRA_PROJECT_KEY"])
				}
			}
		})
	}
}