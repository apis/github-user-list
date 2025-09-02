# Technical Documentation

## Project Overview

**GitHub Organization User Tools** is a Go-based command-line application suite that provides tools for extracting and processing GitHub organization member data. The project consists of two main utilities that work together to fetch user information from GitHub's API and convert it to Excel format for analysis and reporting.

## Tech Stack

### Core Technologies
- **Language**: Go 1.23.6
- **Build System**: Go Modules
- **APIs**: GitHub GraphQL API v4
- **Output Formats**: JSON, Excel (XLSX)

### Dependencies

#### Direct Dependencies
- `github.com/xuri/excelize/v2 v2.9.1` - Excel file generation and manipulation

#### Indirect Dependencies
- `github.com/richardlehane/mscfb v1.0.4` - Microsoft Compound File Binary format support
- `github.com/richardlehane/msoleps v1.0.4` - Microsoft OLE Property Set format support
- `github.com/tiendc/go-deepcopy v1.6.0` - Deep copying utilities
- `github.com/xuri/efp v0.0.1` - Excel formula parser
- `github.com/xuri/nfp v0.0.1` - Number format parser
- `golang.org/x/crypto v0.38.0` - Cryptographic functions
- `golang.org/x/net v0.40.0` - Network utilities
- `golang.org/x/text v0.25.0` - Text processing utilities

#### Development Dependencies
- `github.com/stretchr/testify v1.10.0` - Testing framework

### Standard Library Usage
The `get-users` tool uses only Go's standard library for:
- HTTP client operations (`net/http`)
- JSON marshaling/unmarshaling (`encoding/json`)
- Command-line flag parsing (`flag`)
- Context management (`context`)
- I/O operations (`io`, `os`)

## Project Structure

```
github-user-list/
├── cmd/                           # Command-line applications
│   ├── get-users/                 # GitHub API client
│   │   └── main.go               # Fetches organization members via GraphQL
│   └── get-excel/                # JSON to Excel converter
│       └── main.go               # Converts JSON data to XLSX format
├── docs/                         # Documentation
│   └── get-users-sequence-diagram.md  # Flow diagram and technical details
├── .vscode/                      # VS Code configuration
│   └── settings.json            # Editor settings
├── go.mod                        # Go module definition
├── go.sum                        # Dependency checksums
├── README.md                     # User documentation
└── .gitignore                    # Git ignore rules
```

## Architecture

### Application Design
The project follows a **microservices-inspired CLI architecture** with two independent, single-purpose tools:

1. **Data Extraction Layer** (`get-users`)
   - Interfaces with GitHub GraphQL API
   - Handles authentication and pagination
   - Outputs structured JSON data

2. **Data Transformation Layer** (`get-excel`)
   - Consumes JSON input from any source
   - Transforms data into Excel format
   - Provides configurable output options

### Key Architectural Patterns

#### 1. Command Pattern
Each tool implements the command pattern with:
- Flag-based configuration
- Single responsibility principle
- Clear input/output contracts

#### 2. Pipeline Architecture
```
GitHub API → get-users → JSON → get-excel → Excel
```

#### 3. Error Handling Strategy
- **Fail-fast approach**: Immediate termination on critical errors
- **Comprehensive error context**: Detailed error messages with context
- **Graceful degradation**: Null-safe handling for optional fields

## Data Models

### Core Data Structures

#### UserInfo (get-users output)
```go
type UserInfo struct {
    Login                            string   `json:"login"`
    FullName                         string   `json:"full_name"`
    OrganizationVerifiedDomainEmails []string `json:"organizationVerifiedDomainEmails"`
}
```

#### User (get-excel input)
```go
type User struct {
    Login         string   `json:"login"`
    FullName      string   `json:"full_name"`
    Emails        []string `json:"organizationVerifiedDomainEmails"`
}
```

#### GraphQL Response Structure
```go
type OrganizationResponse struct {
    Organization struct {
        MembersWithRole struct {
            PageInfo struct {
                HasNextPage bool   `json:"hasNextPage"`
                EndCursor   string `json:"endCursor"`
            } `json:"pageInfo"`
            Edges []struct {
                Node struct {
                    Login                            string   `json:"login"`
                    Name                             string   `json:"name"`
                    OrganizationVerifiedDomainEmails []string `json:"organizationVerifiedDomainEmails"`
                } `json:"node"`
            } `json:"edges"`
        } `json:"membersWithRole"`
    } `json:"organization"`
}
```

## API Integration

### GitHub GraphQL API
- **Endpoint**: `https://api.github.com/graphql`
- **Authentication**: Bearer token (Personal Access Token)
- **Required Permissions**:
  - `read:org` - Read organization data
  - `user:email` - Read user email addresses

### GraphQL Query
```graphql
query GetOrgMembers($orgLogin: String!, $first: Int!, $after: String) {
    organization(login: $orgLogin) {
        membersWithRole(first: $first, after: $after) {
            pageInfo {
                hasNextPage
                endCursor
            }
            edges {
                node {
                    login
                    name
                    organizationVerifiedDomainEmails(login: $orgLogin)
                }
            }
        }
    }
}
```

## Key Features

### Pagination Handling
- **Cursor-based pagination** using GitHub's GraphQL API
- **Automatic page traversal** until all members are fetched
- **Configurable page size** (default: 100, customizable via `-pageSize`)

### Data Processing
- **Null-safe email handling**: Converts null verified emails to empty arrays
- **JSON formatting**: Pretty-printed output with 2-space indentation
- **Excel formatting**: Clean tabular layout with headers

### Error Handling
- **HTTP error detection**: Status code validation
- **GraphQL error parsing**: Structured error message extraction
- **Input validation**: Required parameter checking
- **File operation errors**: Comprehensive I/O error handling

## Build and Deployment

### Build Commands
```bash
# Build both applications
go build -o get-users cmd/get-users/main.go
go build -o get-excel cmd/get-excel/main.go

# Build with specific output directory
go build -o bin/get-users cmd/get-users/main.go
go build -o bin/get-excel cmd/get-excel/main.go
```

### Dependencies Management
```bash
# Download dependencies
go mod download

# Update dependencies
go mod tidy

# Verify dependencies
go mod verify
```

## Usage Patterns

### Typical Workflow
```bash
# 1. Fetch organization members
./get-users -org "company-name" -token "ghp_xxx" > users.json

# 2. Convert to Excel
./get-excel -file users.json -output company-users.xlsx

# 3. One-liner with custom page size
./get-users -org "company" -token "token" -pageSize 50 | ./get-excel -file /dev/stdin
```

### Integration Examples
```bash
# Pipeline with jq processing
./get-users -org "company" -token "token" | jq '.[] | select(.organizationVerifiedDomainEmails | length > 0)' | ./get-excel -file filtered-users.json

# Batch processing multiple organizations
for org in org1 org2 org3; do
    ./get-users -org "$org" -token "$token" > "${org}-users.json"
    ./get-excel -file "${org}-users.json" -output "${org}-users.xlsx"
done
```

## Performance Characteristics

### Scalability
- **Memory efficient**: Streaming JSON processing
- **Network optimized**: Configurable page sizes to balance API rate limits
- **Concurrent safe**: No shared state between requests

### Rate Limiting
- **GitHub API limits**: 5,000 requests per hour for authenticated requests
- **Pagination efficiency**: Minimizes API calls through optimal page sizing
- **Error resilience**: Proper error handling for rate limit scenarios

## Security Considerations

### Token Management
- **Environment variable support**: Tokens should be passed via environment variables in production
- **No token persistence**: Tokens are not stored or logged
- **Scope limitation**: Requires minimal necessary permissions

### Data Privacy
- **No data persistence**: Tools process data in memory only
- **Output control**: Users control where data is written
- **Audit trail**: Clear data flow from API to output files

## Development Environment

### VS Code Configuration
The project includes VS Code settings for optimal development experience:
- Go extension integration
- Consistent formatting
- Debugging configuration

### Testing Strategy
- **Unit testing**: Using `testify` framework for assertions
- **Integration testing**: API mocking for GitHub GraphQL responses
- **Error path testing**: Comprehensive error scenario coverage

## Future Extensibility

### Potential Enhancements
1. **Output formats**: Support for CSV, XML, or other formats
2. **Filtering options**: Built-in data filtering capabilities
3. **Caching layer**: Local caching for repeated queries
4. **Batch operations**: Multi-organization processing
5. **Configuration files**: YAML/JSON configuration support
6. **Logging framework**: Structured logging with levels
7. **Metrics collection**: Performance and usage metrics

### Architecture Flexibility
The modular design allows for:
- **Independent deployment** of each tool
- **Easy testing** through clear interfaces
- **Simple maintenance** with separated concerns
- **Extensible data pipeline** through JSON interchange format