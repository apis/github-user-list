# GitHub Organization User Tools

This project provides two tools for working with GitHub organization member data:

1. **get-users**: Fetches and displays information about members of a GitHub organization
2. **get-excel**: Converts JSON user data to Excel spreadsheet format

## Features

- Lists GitHub organization members with their details
- Retrieves organization-verified domain emails for each member
- Outputs data in JSON format for easy processing
- Converts JSON data to Excel spreadsheet
- Supports pagination for large organizations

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

# Build both applications
go build -o get-users cmd/get-users/main.go
go build -o get-excel cmd/get-excel/main.go
```

## Usage

### get-users - Fetch Organization Members

```bash
./get-users -org "your-organization" -token "your-github-token" -pageSize 100
```

#### Command-line Arguments

- `-org` (required): GitHub organization name
- `-token` (required): GitHub personal access token
- `-pageSize` (optional): Number of users to fetch per API request (default: 100)

#### Example

```bash
./get-users -org "acme-corp" -token "ghp_1234567890abcdefghijklmnopqrstuvwxyz" -pageSize 50 > users.json
```

### get-excel - Convert JSON to Excel

```bash
./get-excel -file <json-file-name> [-output <excel-file-name>]
```

This tool reads from the specified JSON file and creates an Excel spreadsheet with the user data.

#### Command-line Arguments

- `-file` (required): Path to the JSON file containing user data
- `-output` (optional): Output Excel file name (default: users.xlsx)

#### Example Workflow

```bash
# Step 1: Fetch users and save to JSON
./get-users -org "acme-corp" -token "your-token" > users.json

# Step 2: Convert to Excel with default filename
./get-excel -file users.json

# Step 3: Convert to Excel with custom filename
./get-excel -file users.json -output acme-corp-users.xlsx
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

## Project Structure

```
cmd/
├── get-users/     # GitHub API client for fetching organization members
│   └── main.go
└── get-excel/     # JSON to Excel converter
    └── main.go
```

## Dependencies

- **get-users**: Uses only Go standard library
- **get-excel**: Requires `github.com/xuri/excelize/v2` for Excel file generation

## Notes

- The `get-users` tool uses GitHub's GraphQL API to efficiently fetch user data with automatic pagination
- Organization-verified domain emails are only available for organizations that have verified domains
- The `get-excel` tool accepts any JSON file name via the `-file` parameter and allows custom output file names via the `-output` parameter
- All users are fetched automatically using pagination, regardless of organization size