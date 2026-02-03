package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	// Command line flags
	apiToken := flag.String("api-token", "", "Qase API token (default: env QASE_API_TOKEN)")
	projectCode := flag.String("project", "", "Project code (required)")
	inputFile := flag.String("file", "", "Input file with test case(s) (JSON or Excel)")
	createTemplate := flag.String("create-template", "", "Create Excel template file")
	
	// Single test case flags
	title := flag.String("title", "", "Test case title")
	description := flag.String("description", "", "Test case description")
	preconditions := flag.String("preconditions", "", "Test case preconditions")
	postconditions := flag.String("postconditions", "", "Test case postconditions")
	severity := flag.Int("severity", 0, "Severity (1-4, where 1=blocker, 2=critical, 3=major, 4=normal)")
	priority := flag.Int("priority", 0, "Priority (1-4, where 1=high, 2=medium, 3=low, 4=not set)")
	suiteID := flag.Int("suite", 0, "Test suite ID")
	
	flag.Parse()

	// Handle template creation
	if *createTemplate != "" {
		if err := CreateExcelTemplate(*createTemplate); err != nil {
			fmt.Printf("Error creating template: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Template created successfully!")
		fmt.Println("You can now edit this file and use it with: -file " + *createTemplate)
		return
	}

	// Get API token from flag or environment variable
	token := *apiToken
	if token == "" {
		token = os.Getenv("QASE_API_TOKEN")
	}

	// Validate required flags
	if token == "" {
		fmt.Println("Error: API token is required")
		fmt.Println("Provide via -api-token flag or set QASE_API_TOKEN environment variable")
		flag.Usage()
		os.Exit(1)
	}

	if *projectCode == "" {
		fmt.Println("Error: Project code is required (-project)")
		flag.Usage()
		os.Exit(1)
	}

	client := NewQaseClient(token)

	var testCases []TestCase

	// Read from file or command line arguments
	if *inputFile != "" {
		cases, err := readTestCasesFromFile(*inputFile)
		if err != nil {
			fmt.Printf("Error reading file: %v\n", err)
			os.Exit(1)
		}
		testCases = cases
	} else {
		// Build single test case from command line
		if *title == "" {
			fmt.Println("Error: Title is required when not using file input (-title)")
			flag.Usage()
			os.Exit(1)
		}

		tc := TestCase{
			Title:          *title,
			Description:    *description,
			Preconditions:  *preconditions,
			Postconditions: *postconditions,
		}

		if *severity > 0 {
			tc.Severity = *severity
		}
		if *priority > 0 {
			tc.Priority = *priority
		}
		if *suiteID > 0 {
			tc.SuiteID = *suiteID
		}

		testCases = []TestCase{tc}
	}

	// Create test cases
	fmt.Printf("\nCreating %d test case(s) in project %s...\n", len(testCases), *projectCode)
	fmt.Println("================================================")
	
	successCount := 0
	failCount := 0
	
	for i, tc := range testCases {
		result, err := client.CreateTestCase(*projectCode, tc)
		if err != nil {
			fmt.Printf("✗ Error creating test case %d (%s): %v\n", i+1, tc.Title, err)
			failCount++
			continue
		}
		
		fmt.Printf("✓ Created test case: %s (ID: %d)\n", result.Title, result.ID)
		successCount++
	}
	
	fmt.Println("================================================")
	fmt.Printf("Total: %d | Success: %d | Failed: %d\n", len(testCases), successCount, failCount)
}

// readTestCasesFromFile automatically detects file type and reads test cases
func readTestCasesFromFile(filename string) ([]TestCase, error) {
	// Check if file exists
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		return nil, fmt.Errorf("file does not exist: %s", filename)
	}

	// Detect file type by extension
	ext := strings.ToLower(filepath.Ext(filename))
	
	fmt.Printf("Detected file type: %s\n", ext)
	
	switch ext {
	case ".json":
		return readJSONFile(filename)
	case ".xlsx", ".xls":
		return readExcelFile(filename)
	default:
		return nil, fmt.Errorf("unsupported file format: %s (supported: .json, .xlsx, .xls)", ext)
	}
}

// readJSONFile reads test cases from JSON file
func readJSONFile(filename string) ([]TestCase, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open JSON file: %w", err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read JSON file: %w", err)
	}

	var testCases []TestCase
	if err := json.Unmarshal(data, &testCases); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	fmt.Printf("Successfully read %d test case(s) from JSON file\n", len(testCases))
	return testCases, nil
}
