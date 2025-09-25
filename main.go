package main

import (
	"flag"
	"fmt"
	"os"
)

const version = "1.0.0"

func main() {
	var (
		summary     = flag.String("summary", "", "Ticket summary/name (required)")
		parent      = flag.String("parent", "", "Parent ticket key (optional)")
		issueType   = flag.String("type", "Task", "Issue type (Task, Story, Bug, etc.)")
		description = flag.String("description", "", "Ticket description (optional)")
		estimation  = flag.Float64("estimation", 0, "Story points estimation (optional)")
		assignee    = flag.String("assignee", "", "Assignee account ID (optional)")
		showVersion = flag.Bool("version", false, "Show version information")
	)

	flag.Parse()

	if *showVersion {
		fmt.Printf("JIRA CLI v%s\n", version)
		fmt.Println("A command-line tool for creating JIRA tickets")
		fmt.Println("Designed for seamless integration with coding assistants")
		os.Exit(0)
	}

	if *summary == "" {
		fmt.Println("Error: summary is required")
		flag.Usage()
		os.Exit(1)
	}

	if err := validateIssueType(*issueType); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	if err := validateParentTicket(*parent); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	config, err := getConfig()
	if err != nil {
		fmt.Printf("Configuration error: %v\n", err)
		os.Exit(1)
	}

	issue := newJiraIssue(*summary, *parent, *issueType, *description, *estimation, *assignee, config.ProjectKey)

	issueKey, issueURL, err := postJiraIssue(issue, config)
	if err != nil {
		fmt.Printf("Error creating ticket: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Ticket created successfully!\n")
	fmt.Printf("   Key: %s\n", issueKey)
	fmt.Printf("   URL: %s\n", issueURL)
}
