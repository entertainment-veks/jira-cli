package main

import (
	"testing"
)

func TestValidateIssueType(t *testing.T) {
	tests := []struct {
		name      string
		issueType string
		wantError bool
	}{
		{"Valid Task", "Task", false},
		{"Valid Story", "Story", false},
		{"Valid Bug", "Bug", false},
		{"Valid Epic", "Epic", false},
		{"Valid Sub-task", "Sub-task", false},
		{"Valid Improvement", "Improvement", false},
		{"Valid New Feature", "New Feature", false},
		{"Valid Technical task", "Technical task", false},
		{"Case insensitive task", "task", false},
		{"Case insensitive story", "STORY", false},
		{"Case insensitive bug", "bUg", false},
		{"Invalid type", "InvalidType", true},
		{"Empty string", "", true},
		{"Random string", "xyz", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateIssueType(tt.issueType)
			if (err != nil) != tt.wantError {
				t.Errorf("validateIssueType(%q) error = %v, wantError %v", tt.issueType, err, tt.wantError)
			}
		})
	}
}

func TestValidateParentTicket(t *testing.T) {
	tests := []struct {
		name      string
		parent    string
		wantError bool
	}{
		{"Valid ticket key", "PROJ-123", false},
		{"Valid with multiple letters", "ABC-456", false},
		{"Valid with numbers in project", "AB123-789", false},
		{"Empty string (optional)", "", false},
		{"Invalid - no dash", "PROJ123", true},
		{"Invalid - no number", "PROJ-", true},
		{"Invalid - no project", "-123", true},
		{"Invalid - lowercase", "proj-123", true},
		{"Invalid - special chars", "PROJ-123@", true},
		{"Invalid - spaces", "PROJ - 123", true},
		{"Invalid - letters after number", "PROJ-123abc", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateParentTicket(tt.parent)
			if (err != nil) != tt.wantError {
				t.Errorf("validateParentTicket(%q) error = %v, wantError %v", tt.parent, err, tt.wantError)
			}
		})
	}
}

func TestValidateJiraURL(t *testing.T) {
	tests := []struct {
		name      string
		url       string
		wantError bool
	}{
		{"Valid HTTPS URL", "https://company.atlassian.net", false},
		{"Valid HTTP URL", "http://localhost:8080", false},
		{"Valid with path", "https://company.atlassian.net/path", false},
		{"Valid with port", "https://company.com:443", false},
		{"Invalid - no scheme", "company.atlassian.net", true},
		{"Invalid - wrong scheme", "ftp://company.atlassian.net", true},
		{"Invalid - no host", "https://", true},
		{"Invalid - malformed", "not-a-url", true},
		{"Invalid - empty", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateJiraURL(tt.url)
			if (err != nil) != tt.wantError {
				t.Errorf("validateJiraURL(%q) error = %v, wantError %v", tt.url, err, tt.wantError)
			}
		})
	}
}