# JIRA CLI for Coding Assistants

A lightweight command-line tool that enables seamless JIRA ticket creation through any coding assistant (Claude Code, GitHub Copilot Chat, Cursor, etc.). Perfect for developers who want to streamline ticket decomposition and team task management without leaving their development environment.

## Why This Tool?

As a developer using AI coding assistants, you shouldn't need to switch contexts or purchase specialized AI tools just to create JIRA tickets. This CLI bridges that gap by providing:

- **Seamless integration** with your existing coding assistant workflow
- **Efficient ticket decomposition** - break down epics into subtasks quickly
- **Team management** - create and assign tickets to team members effortlessly
- **Stay in context** - manage JIRA operations without leaving your IDE

## Features

- ✅ Create JIRA tickets with customizable fields
- ✅ Support for subtasks and parent ticket relationships
- ✅ Story point estimation
- ✅ Assignee management
- ✅ Flexible issue types (Task, Story, Bug, Epic, etc.)
- ✅ Environment-based configuration (secure, no hardcoded credentials)

## Quick Start

### Prerequisites

- Go 1.21 or higher
- JIRA account with API access
- JIRA API token ([generate here](https://id.atlassian.com/manage-profile/security/api-tokens))

### Installation

```bash
# Clone the repository
git clone https://github.com/yourusername/jira-cli.git
cd jira-cli

# Build the binary
go build -o jira-cli main.go

# Make it executable and add to PATH (optional)
chmod +x jira-cli
mv jira-cli /usr/local/bin/
```

### Configuration

Set up your environment variables:

```bash
export JIRA_URL="https://yourcompany.atlassian.net"
export JIRA_API_KEY="your-api-token-here"
export JIRA_EMAIL="your-email@company.com"
export JIRA_PROJECT_KEY="YOUR-PROJECT-KEY"
```

For persistent configuration, add these to your `.bashrc`, `.zshrc`, or create a `.env` file.

## Usage

### Basic ticket creation
```bash
jira-cli -summary "Implement user authentication feature"
```

### Create a subtask
```bash
jira-cli -summary "Add login form validation" -parent "PROJ-123" -type "Sub-task"
```

### Create with full details
```bash
jira-cli -summary "Fix database connection timeout" \
         -type "Bug" \
         -description "Users experiencing timeouts during peak hours" \
         -estimation 3 \
         -assignee "account-id-here"
```

### Available Options

| Flag | Description | Required | Example |
|------|-------------|----------|---------|
| `-summary` | Ticket title/summary | ✅ | `"Fix login bug"` |
| `-type` | Issue type | ❌ | `"Task"` (default), `"Story"`, `"Bug"`, `"Sub-task"` |
| `-parent` | Parent ticket key for subtasks | ❌ | `"PROJ-123"` |
| `-description` | Detailed description | ❌ | `"Detailed explanation..."` |
| `-estimation` | Story points | ❌ | `5` |
| `-assignee` | Assignee account ID | ❌ | `"5d6f7g8h9i0j1k2l"` |

## Use Cases with Coding Assistants

### 1. Epic Decomposition
Ask your coding assistant to help break down a large feature:

**You:** "Help me decompose this epic into smaller tasks: 'User Profile Management System'"

**Assistant:** "I'll break this down and create the tickets for you:"
```bash
# Create the epic first
jira-cli -summary "User Profile Management System" -type "Epic"

# Then create subtasks
jira-cli -summary "Design user profile database schema" -parent "PROJ-123" -type "Sub-task" -estimation 2
jira-cli -summary "Implement profile CRUD API endpoints" -parent "PROJ-123" -type "Sub-task" -estimation 5
jira-cli -summary "Build profile edit UI components" -parent "PROJ-123" -type "Sub-task" -estimation 3
jira-cli -summary "Add profile image upload functionality" -parent "PROJ-123" -type "Sub-task" -estimation 3
```

### 2. Team Task Assignment
Quickly assign tickets to team members:

**You:** "Create tickets for the authentication refactoring and assign them to the team"

**Assistant:**
```bash
jira-cli -summary "Refactor JWT token validation" -assignee "john.doe.account.id" -estimation 2
jira-cli -summary "Update authentication middleware" -assignee "jane.smith.account.id" -estimation 3
jira-cli -summary "Add OAuth2 integration tests" -assignee "mike.wilson.account.id" -estimation 4
```

### 3. Bug Triage
Convert issues found during code review into tracked tickets:

**You:** "I found these issues during code review, create tickets for them"

**Assistant:**
```bash
jira-cli -summary "Memory leak in user session handler" -type "Bug" -description "Sessions not properly cleaned up after logout"
jira-cli -summary "Race condition in notification service" -type "Bug" -description "Multiple threads accessing shared notification queue"
```

## Integration Examples

### With Claude Code
```
You: Create a ticket for implementing Redis caching
Assistant: I'll create a JIRA ticket for implementing Redis caching:
[runs: jira-cli -summary "Implement Redis caching layer" -type "Task" -description "Add Redis caching to improve API response times" -estimation 5]
```

### With GitHub Copilot Chat
```
You: @workspace /createticket Fix the database connection pool exhaustion
Assistant: I'll create a bug ticket for the database connection pool issue:
[runs: jira-cli -summary "Fix database connection pool exhaustion" -type "Bug" -description "Connection pool running out during high load" -estimation 3]
```

## Tips for Effective Usage

1. **Set up shell aliases** for common operations:
   ```bash
   alias jira-task='jira-cli -type Task'
   alias jira-bug='jira-cli -type Bug'
   alias jira-story='jira-cli -type Story'
   ```

2. **Use descriptive summaries** that your team can understand at a glance

3. **Consistent estimation** helps with sprint planning

4. **Parent-child relationships** keep related work organized

## Configuration

### Environment Variables
- `JIRA_URL`: Your Atlassian instance URL
- `JIRA_API_KEY`: Your personal API token
- `JIRA_EMAIL`: Email associated with your JIRA account
- `JIRA_PROJECT_KEY`: Default project key for ticket creation

### Finding Your Account ID
To assign tickets, you'll need account IDs. Get them from:
```bash
curl -u "your-email:your-api-token" \
     "https://yourcompany.atlassian.net/rest/api/3/users/search?query=username"
```

## Troubleshooting

### Common Issues

**"Configuration error: missing required environment variables"**
- Make sure all four environment variables are set
- Check for typos in variable names

**"failed to create issue: Unauthorized (status: 401)"**
- Verify your API token is correct and not expired
- Ensure your email matches your JIRA account

**"failed to create issue: Bad Request (status: 400)"**
- Check that your project key exists and you have permission to create tickets
- Verify issue type is valid for your project

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

Built for developers who want to stay in their coding flow while managing project tasks efficiently. Perfect companion for AI-assisted development workflows.