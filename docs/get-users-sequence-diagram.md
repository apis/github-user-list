# Get Users Flow - Sequence Diagram

```mermaid
sequenceDiagram
    participant User
    participant CLI as get-users CLI
    participant Parser as Flag Parser
    participant Context as Go Context
    participant HTTP as HTTP Client
    participant GitHub as GitHub GraphQL API
    participant JSON as JSON Encoder
    participant Stdout

    User->>CLI: Execute ./get-users -org "org-name" -token "token" -pageSize 100
    
    CLI->>Parser: Parse command line flags
    Parser-->>CLI: Return parsed flags (org, token, pageSize)
    
    alt Missing required flags
        CLI->>User: Display usage and exit with error
    end
    
    CLI->>Context: Create context.Background()
    Context-->>CLI: Return context
    
    CLI->>CLI: Initialize variables (userInfoList, hasNextPage=true, endCursor="")
    
    Note over CLI: Start pagination loop
    loop While hasNextPage is true
        CLI->>CLI: Prepare GraphQL query variables
        Note over CLI: Variables: orgLogin, first (pageSize), after (cursor)
        
        CLI->>HTTP: executeGraphQLQuery(ctx, query, variables, token)
        
        HTTP->>HTTP: Marshal GraphQL request to JSON
        HTTP->>HTTP: Create HTTP POST request to api.github.com/graphql
        HTTP->>HTTP: Set Authorization header (Bearer token)
        HTTP->>HTTP: Set Content-Type header (application/json)
        
        HTTP->>GitHub: POST /graphql with query
        Note over GitHub: Query: GetOrgMembers with pagination
        
        GitHub-->>HTTP: HTTP Response (200 OK + JSON data)
        
        HTTP->>HTTP: Read response body
        
        alt HTTP Error (non-200 status)
            HTTP-->>CLI: Return error
            CLI->>User: Log fatal error and exit
        end
        
        HTTP->>HTTP: Parse GraphQL response
        
        alt GraphQL Errors
            HTTP-->>CLI: Return GraphQL error
            CLI->>User: Log fatal error and exit
        end
        
        HTTP-->>CLI: Return raw JSON data
        
        CLI->>CLI: Unmarshal JSON to OrganizationResponse struct
        
        alt JSON Parse Error
            CLI->>User: Log fatal error and exit
        end
        
        Note over CLI: Process current page of users
        loop For each user in current page
            CLI->>CLI: Extract user data (login, name, verified emails)
            CLI->>CLI: Handle null verified emails (convert to empty array)
            CLI->>CLI: Append UserInfo to userInfoList
        end
        
        CLI->>CLI: Update pagination variables
        Note over CLI: hasNextPage = response.pageInfo.hasNextPage<br/>endCursor = response.pageInfo.endCursor
    end
    
    Note over CLI: All pages fetched, prepare output
    CLI->>JSON: Create JSON encoder with indentation
    CLI->>JSON: Encode userInfoList to JSON
    
    alt JSON Encoding Error
        CLI->>User: Log fatal error and exit
    end
    
    JSON->>Stdout: Write formatted JSON output
    Stdout-->>User: Display user data as JSON
    
    CLI-->>User: Program exits successfully
```

## Flow Description

### 1. **Initialization Phase**
- User executes the CLI with required parameters (org, token) and optional pageSize
- Application parses command-line flags and validates required parameters
- Creates a Go context for the HTTP operations

### 2. **Pagination Loop**
The application uses GitHub's GraphQL API with cursor-based pagination:

- **Query Preparation**: Constructs GraphQL query variables including organization name, page size, and cursor (for subsequent pages)
- **HTTP Request**: Creates and sends POST request to GitHub's GraphQL endpoint with proper authentication
- **Response Processing**: Handles HTTP and GraphQL errors, parses the JSON response
- **Data Extraction**: Processes each user in the current page, extracting login, full name, and verified domain emails
- **Pagination Control**: Updates pagination variables based on response metadata

### 3. **Output Phase**
- Collects all user data from all pages
- Encodes the complete user list as formatted JSON
- Outputs to stdout for consumption by other tools or redirection to files

## Key Features

- **Automatic Pagination**: Handles organizations of any size by automatically fetching all pages
- **Error Handling**: Comprehensive error handling for network, HTTP, and GraphQL errors
- **Data Transformation**: Converts GitHub's nested GraphQL response to a clean, flat JSON structure
- **Null Safety**: Handles cases where users don't have verified domain emails

## Data Flow

```
Input: CLI Args → Validation → GraphQL Query → HTTP Request → GitHub API
                                     ↓
Output: JSON to Stdout ← JSON Encoding ← Data Processing ← HTTP Response
```