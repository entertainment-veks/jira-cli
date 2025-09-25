package main

import (
	"encoding/json"
	"testing"
)

func TestNewJiraIssue(t *testing.T) {
	tests := []struct {
		name        string
		summary     string
		parent      string
		issueType   string
		description string
		estimation  float64
		assignee    string
		projectKey  string
	}{
		{
			name:        "Basic task",
			summary:     "Test task",
			parent:      "",
			issueType:   "Task",
			description: "",
			estimation:  0,
			assignee:    "",
			projectKey:  "TEST",
		},
		{
			name:        "Full featured story",
			summary:     "User login feature",
			parent:      "TEST-100",
			issueType:   "Story",
			description: "Implement user authentication",
			estimation:  5,
			assignee:    "account123",
			projectKey:  "PROJ",
		},
		{
			name:        "Bug with description",
			summary:     "Fix login bug",
			parent:      "",
			issueType:   "Bug",
			description: "Users cannot login",
			estimation:  0,
			assignee:    "",
			projectKey:  "BUG",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			issue := newJiraIssue(tt.summary, tt.parent, tt.issueType, tt.description, tt.estimation, tt.assignee, tt.projectKey)

			// Test required fields
			if issue.Fields.Project.Key != tt.projectKey {
				t.Errorf("newJiraIssue().Fields.Project.Key = %v, want %v", issue.Fields.Project.Key, tt.projectKey)
			}

			if issue.Fields.Summary != tt.summary {
				t.Errorf("newJiraIssue().Fields.Summary = %v, want %v", issue.Fields.Summary, tt.summary)
			}

			if issue.Fields.IssueType.Name != tt.issueType {
				t.Errorf("newJiraIssue().Fields.IssueType.Name = %v, want %v", issue.Fields.IssueType.Name, tt.issueType)
			}

			// Test optional fields
			if tt.parent != "" {
				if issue.Fields.Parent == nil {
					t.Error("newJiraIssue().Fields.Parent should not be nil when parent is provided")
				} else if issue.Fields.Parent.Key != tt.parent {
					t.Errorf("newJiraIssue().Fields.Parent.Key = %v, want %v", issue.Fields.Parent.Key, tt.parent)
				}
			} else {
				if issue.Fields.Parent != nil {
					t.Error("newJiraIssue().Fields.Parent should be nil when no parent is provided")
				}
			}

			if tt.description != "" {
				if issue.Fields.Description.Type != "doc" {
					t.Errorf("newJiraIssue().Fields.Description.Type = %v, want 'doc'", issue.Fields.Description.Type)
				}
				if issue.Fields.Description.Version != 1 {
					t.Errorf("newJiraIssue().Fields.Description.Version = %v, want 1", issue.Fields.Description.Version)
				}
				if len(issue.Fields.Description.Content) != 1 {
					t.Errorf("newJiraIssue().Fields.Description.Content length = %v, want 1", len(issue.Fields.Description.Content))
				}
				if issue.Fields.Description.Content[0].Type != "paragraph" {
					t.Errorf("newJiraIssue().Fields.Description.Content[0].Type = %v, want 'paragraph'", issue.Fields.Description.Content[0].Type)
				}
				if issue.Fields.Description.Content[0].Content[0].Text != tt.description {
					t.Errorf("newJiraIssue().Fields.Description.Content[0].Content[0].Text = %v, want %v", issue.Fields.Description.Content[0].Content[0].Text, tt.description)
				}
			}

			if tt.estimation > 0 {
				if issue.Fields.StoryPoints == nil {
					t.Error("newJiraIssue().Fields.StoryPoints should not be nil when estimation is provided")
				} else if *issue.Fields.StoryPoints != tt.estimation {
					t.Errorf("newJiraIssue().Fields.StoryPoints = %v, want %v", *issue.Fields.StoryPoints, tt.estimation)
				}
			} else {
				if issue.Fields.StoryPoints != nil {
					t.Error("newJiraIssue().Fields.StoryPoints should be nil when no estimation is provided")
				}
			}

			if tt.assignee != "" {
				if issue.Fields.Assignee == nil {
					t.Error("newJiraIssue().Fields.Assignee should not be nil when assignee is provided")
				} else if issue.Fields.Assignee.AccountID != tt.assignee {
					t.Errorf("newJiraIssue().Fields.Assignee.AccountID = %v, want %v", issue.Fields.Assignee.AccountID, tt.assignee)
				}
			} else {
				if issue.Fields.Assignee != nil {
					t.Error("newJiraIssue().Fields.Assignee should be nil when no assignee is provided")
				}
			}
		})
	}
}

func TestJiraIssueJSONSerialization(t *testing.T) {
	issue := newJiraIssue(
		"Test issue",
		"PROJ-123",
		"Story",
		"Test description",
		3.0,
		"account456",
		"TEST",
	)

	// Test that the issue can be marshaled to JSON
	jsonData, err := json.Marshal(issue)
	if err != nil {
		t.Errorf("Failed to marshal JiraIssue to JSON: %v", err)
	}

	// Test that the JSON contains expected fields
	var result map[string]interface{}
	if err := json.Unmarshal(jsonData, &result); err != nil {
		t.Errorf("Failed to unmarshal JSON: %v", err)
	}

	fields, ok := result["fields"].(map[string]interface{})
	if !ok {
		t.Error("JSON should contain 'fields' object")
		return
	}

	// Check project
	project, ok := fields["project"].(map[string]interface{})
	if !ok {
		t.Error("Fields should contain 'project' object")
	} else if project["key"] != "TEST" {
		t.Errorf("Project key = %v, want 'TEST'", project["key"])
	}

	// Check summary
	if fields["summary"] != "Test issue" {
		t.Errorf("Summary = %v, want 'Test issue'", fields["summary"])
	}

	// Check issue type
	issueType, ok := fields["issuetype"].(map[string]interface{})
	if !ok {
		t.Error("Fields should contain 'issuetype' object")
	} else if issueType["name"] != "Story" {
		t.Errorf("Issue type name = %v, want 'Story'", issueType["name"])
	}

	// Check parent
	parent, ok := fields["parent"].(map[string]interface{})
	if !ok {
		t.Error("Fields should contain 'parent' object")
	} else if parent["key"] != "PROJ-123" {
		t.Errorf("Parent key = %v, want 'PROJ-123'", parent["key"])
	}

	// Check assignee
	assignee, ok := fields["assignee"].(map[string]interface{})
	if !ok {
		t.Error("Fields should contain 'assignee' object")
	} else if assignee["accountId"] != "account456" {
		t.Errorf("Assignee account ID = %v, want 'account456'", assignee["accountId"])
	}

	// Check story points (should be in customfield_10016)
	if fields["customfield_10016"] != 3.0 {
		t.Errorf("Story points = %v, want 3.0", fields["customfield_10016"])
	}
}