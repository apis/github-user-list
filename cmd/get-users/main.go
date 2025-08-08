package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

// UserInfo represents the user information we want to output
type UserInfo struct {
	Login                            string   `json:"login"`
	FullName                         string   `json:"full_name"`
	OrganizationVerifiedDomainEmails []string `json:"organizationVerifiedDomainEmails"`
}

// GraphQLRequest represents a GitHub GraphQL API request
type GraphQLRequest struct {
	Query     string                 `json:"query"`
	Variables map[string]interface{} `json:"variables,omitempty"`
}

// GraphQLResponse represents a GitHub GraphQL API response
type GraphQLResponse struct {
	Data   json.RawMessage `json:"data,omitempty"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors,omitempty"`
}

// OrganizationResponse represents the structure of the GraphQL response for organization members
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

func main() {
	// Parse command-line arguments
	orgName := flag.String("org", "", "GitHub organization name (required)")
	token := flag.String("token", "", "GitHub personal access token (required)")
	pageSize := flag.Int("pageSize", 100, "Retrieval page size (default: 100)")
	flag.Parse()

	// Validate required arguments
	if *orgName == "" || *token == "" {
		flag.Usage()
		log.Fatal("Error: org and token are required")
	}

	// Create context
	ctx := context.Background()

	// Define the GraphQL query with pagination support
	query := `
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
	`

	// Create user info list
	var userInfoList []UserInfo

	// Initialize pagination variables
	hasNextPage := true
	var endCursor string

	// Fetch all pages of users
	for hasNextPage {
		// Set up variables for the query
		variables := map[string]interface{}{
			"orgLogin": *orgName,
			"first":    *pageSize,
		}

		// Add cursor for pagination if not the first page
		if endCursor != "" {
			variables["after"] = endCursor
		}

		// Execute the GraphQL query
		responseData, err := executeGraphQLQuery(ctx, query, variables, *token)
		if err != nil {
			log.Fatalf("Error executing GraphQL query: %v", err)
		}

		// Parse the response
		var orgResponse OrganizationResponse
		if err := json.Unmarshal(responseData, &orgResponse); err != nil {
			log.Fatalf("Error parsing GraphQL response: %v", err)
		}

		// Process users from this page
		for _, edge := range orgResponse.Organization.MembersWithRole.Edges {
			user := edge.Node
			// Ensure users without verified domains have an empty array instead of null
			verifiedEmails := user.OrganizationVerifiedDomainEmails
			if verifiedEmails == nil {
				verifiedEmails = []string{}
			}
			userInfoList = append(userInfoList, UserInfo{
				Login:                            user.Login,
				FullName:                         user.Name,
				OrganizationVerifiedDomainEmails: verifiedEmails,
			})
		}

		// Update pagination variables for next iteration
		hasNextPage = orgResponse.Organization.MembersWithRole.PageInfo.HasNextPage
		endCursor = orgResponse.Organization.MembersWithRole.PageInfo.EndCursor
	}

	// Output as JSON to stdout
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(userInfoList); err != nil {
		log.Fatalf("Error encoding JSON: %v", err)
	}
}

// executeGraphQLQuery executes a GraphQL query against the GitHub API
func executeGraphQLQuery(ctx context.Context, query string, variables map[string]interface{}, token string) (json.RawMessage, error) {
	// Create the request body
	requestBody := GraphQLRequest{
		Query:     query,
		Variables: variables,
	}

	// Marshal the request body to JSON
	requestJSON, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("error marshaling request: %w", err)
	}

	// Create the HTTP request
	req, err := http.NewRequestWithContext(
		ctx,
		"POST",
		"https://api.github.com/graphql",
		bytes.NewBuffer(requestJSON),
	)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	// Set headers
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	// Execute the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error executing request: %w", err)
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response: %w", err)
	}

	// Check for HTTP errors
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GraphQL request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse the response
	var graphQLResponse GraphQLResponse
	if err := json.Unmarshal(body, &graphQLResponse); err != nil {
		return nil, fmt.Errorf("error parsing response: %w", err)
	}

	// Check for GraphQL errors
	if len(graphQLResponse.Errors) > 0 {
		return nil, fmt.Errorf("GraphQL error: %s", graphQLResponse.Errors[0].Message)
	}

	return graphQLResponse.Data, nil
}
