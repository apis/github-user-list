package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/xuri/excelize/v2"
)

type User struct {
	Login         string   `json:"login"`
	FullName      string   `json:"full_name"`
	Emails        []string `json:"organizationVerifiedDomainEmails"`
}

func main() {
	// Define command line flags
	jsonFile := flag.String("file", "", "JSON file to process (required)")
	outputFile := flag.String("output", "users.xlsx", "Output Excel file name (default: users.xlsx)")
	flag.Parse()
	
	// Check if JSON file name is provided
	if *jsonFile == "" {
		flag.Usage()
		log.Fatal("Error: -file parameter is required")
	}
	
	// Read the JSON file
	data, err := os.ReadFile(*jsonFile)
	if err != nil {
		log.Fatalf("failed to read file %s: %v", *jsonFile, err)
	}

	// Unmarshal the JSON data
	var users []User
	if err := json.Unmarshal(data, &users); err != nil {
		log.Fatalf("failed to unmarshal json: %v", err)
	}

	// Create a new spreadsheet
	f := excelize.NewFile()
	// Create a new sheet
	index, err := f.NewSheet("Sheet1")
    if err != nil {
        fmt.Println(err)
        return
    }
	// Set header values
	f.SetCellValue("Sheet1", "A1", "Login")
	f.SetCellValue("Sheet1", "B1", "Full Name")
	f.SetCellValue("Sheet1", "C1", "Emails")

	// Write data to the sheet
	for i, user := range users {
		row := i + 2
		f.SetCellValue("Sheet1", fmt.Sprintf("A%d", row), user.Login)
		f.SetCellValue("Sheet1", fmt.Sprintf("B%d", row), user.FullName)
		// Join emails with a comma
		f.SetCellValue("Sheet1", fmt.Sprintf("C%d", row), join(user.Emails, ", "))
	}

	// Set active sheet of the workbook
	f.SetActiveSheet(index)

	// Save the spreadsheet
	if err := f.SaveAs(*outputFile); err != nil {
		log.Fatalf("failed to save spreadsheet: %v", err)
	}

	fmt.Printf("Successfully created %s\n", *outputFile)
}

// join is a helper function to join a slice of strings with a separator
func join(s []string, sep string) string {
	var res string
	for i, v := range s {
		if i > 0 {
			res += sep
		}
		res += v
	}
	return res
}
