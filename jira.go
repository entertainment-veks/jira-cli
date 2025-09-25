package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type JiraIssue struct {
	Fields JiraFields `json:"fields"`
}

type JiraFields struct {
	Project     JiraProject   `json:"project"`
	Summary     string        `json:"summary"`
	Description JiraContent   `json:"description"`
	IssueType   JiraIssueType `json:"issuetype"`
	Parent      *JiraParent   `json:"parent,omitempty"`
	Assignee    *JiraAssignee `json:"assignee,omitempty"`
	StoryPoints *float64      `json:"customfield_10016,omitempty"`
}

type JiraProject struct {
	Key string `json:"key"`
}

type JiraContent struct {
	Type    string        `json:"type"`
	Version int           `json:"version"`
	Content []JiraElement `json:"content"`
}

type JiraElement struct {
	Type    string     `json:"type"`
	Content []JiraText `json:"content"`
}

type JiraText struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type JiraIssueType struct {
	Name string `json:"name"`
}

type JiraParent struct {
	Key string `json:"key"`
}

type JiraAssignee struct {
	AccountID string `json:"accountId"`
}

type JiraResponse struct {
	Key  string `json:"key"`
	Self string `json:"self"`
}

func newJiraIssue(summary, parent, issueType, description string, estimation float64, assignee, projectKey string) JiraIssue {
	issue := JiraIssue{
		Fields: JiraFields{
			Project:   JiraProject{Key: projectKey},
			Summary:   summary,
			IssueType: JiraIssueType{Name: issueType},
		},
	}

	if description != "" {
		issue.Fields.Description = JiraContent{
			Type:    "doc",
			Version: 1,
			Content: []JiraElement{{
				Type: "paragraph",
				Content: []JiraText{{
					Type: "text",
					Text: description,
				}},
			}},
		}
	}

	if parent != "" {
		issue.Fields.Parent = &JiraParent{Key: parent}
	}

	if estimation > 0 {
		issue.Fields.StoryPoints = &estimation
	}

	if assignee != "" {
		issue.Fields.Assignee = &JiraAssignee{AccountID: assignee}
	}

	return issue
}

func postJiraIssue(issue JiraIssue, config *Config) (string, string, error) {
	jsonData, err := json.Marshal(issue)
	if err != nil {
		return "", "", fmt.Errorf("failed to marshal JSON: %v", err)
	}

	url := fmt.Sprintf("%s/rest/api/3/issue", strings.TrimRight(config.JiraURL, "/"))
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", "", fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.SetBasicAuth(config.Email, config.APIKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	var buf bytes.Buffer
	buf.ReadFrom(resp.Body)

	switch resp.StatusCode {
	case http.StatusCreated:
		var jiraResp JiraResponse
		if err := json.Unmarshal(buf.Bytes(), &jiraResp); err != nil {
			return "", "", fmt.Errorf("failed to parse response: %v", err)
		}
		ticketURL := fmt.Sprintf("%s/browse/%s", strings.TrimRight(config.JiraURL, "/"), jiraResp.Key)
		return jiraResp.Key, ticketURL, nil

	case http.StatusUnauthorized:
		return "", "", fmt.Errorf("authentication failed - check your API key and email")
	case http.StatusForbidden:
		return "", "", fmt.Errorf("access denied - check your permissions for project '%s'", config.ProjectKey)
	case http.StatusNotFound:
		return "", "", fmt.Errorf("project '%s' not found - verify your project key", config.ProjectKey)
	case http.StatusBadRequest:
		return "", "", fmt.Errorf("invalid request - check your issue type and field values: %s", buf.String())
	default:
		return "", "", fmt.Errorf("failed to create issue: %s (status: %d)", buf.String(), resp.StatusCode)
	}
}
