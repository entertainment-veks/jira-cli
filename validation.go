package main

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

func validateIssueType(issueType string) error {
	validTypes := []string{
		"Task", "Story", "Bug", "Epic", "Sub-task",
		"Improvement", "New Feature", "Technical task",
	}

	for _, validType := range validTypes {
		if strings.EqualFold(issueType, validType) {
			return nil
		}
	}

	return fmt.Errorf("invalid issue type '%s'. Valid types: %s",
		issueType, strings.Join(validTypes, ", "))
}

func validateParentTicket(parent string) error {
	if parent == "" {
		return nil
	}

	ticketKeyPattern := `^[A-Z][A-Z0-9]+-\d+$`
	matched, err := regexp.MatchString(ticketKeyPattern, parent)
	if err != nil {
		return fmt.Errorf("error validating parent ticket: %v", err)
	}

	if !matched {
		return fmt.Errorf("invalid parent ticket format '%s'. Expected format: PROJECT-123", parent)
	}

	return nil
}

func validateJiraURL(jiraURL string) error {
	parsedURL, err := url.Parse(jiraURL)
	if err != nil {
		return fmt.Errorf("malformed URL: %v", err)
	}

	if parsedURL.Scheme != "https" && parsedURL.Scheme != "http" {
		return fmt.Errorf("URL must start with http:// or https://")
	}

	if parsedURL.Host == "" {
		return fmt.Errorf("URL must have a valid host")
	}

	return nil
}
