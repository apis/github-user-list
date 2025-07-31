# GitHub Organization User List

This application fetches and displays information about members of a GitHub organization, including their login, full name, and organization-verified domain emails.

## Features

- Lists GitHub organization members with their details
- Retrieves organization-verified domain emails for each member
- Outputs data in JSON format for easy processing
- Configurable limit for the number of users to display

## Requirements

- Go 1.23 or higher
- GitHub Personal Access Token with appropriate permissions:
  - `read:org` to read organization data
  - `user:email` to read user emails

## Installation

```bash
# Clone the repository
git clone https://github.com/yourusername/github-user-list.git
cd github-user-list

# Build the application
go build -o github-user-list main.go
```

## Usage

```bash
./github-user-list -org "your-organization" -token "your-github-token" -limit 50
```

### Command-line Arguments

- `-org` (required): GitHub organization name
- `-token` (required): GitHub personal access token
- `-limit` (optional): Number of users to show (default: 100)

### Example

```bash
./github-user-list -org "acme-corp" -token "ghp_1234567890abcdefghijklmnopqrstuvwxyz" -limit 25
```

## Output Format

The application outputs JSON data to stdout with the following structure:

```json
[
  {
    "login": "username1",
    "full_name": "User Name",
    "organizationVerifiedDomainEmails": [
      "user@verified-domain.com"
    ]
  },
  {
    "login": "username2",
    "full_name": "Another User",
    "organizationVerifiedDomainEmails": [
      "another@verified-domain.com",
      "user@another-verified-domain.com"
    ]
  }
]
```

## Notes

- The application uses GitHub's GraphQL API to efficiently fetch user data
- Organization-verified domain emails are only available for organizations that have verified domains
- The number of users returned may be limited by GitHub's API rate limits and pagination settings