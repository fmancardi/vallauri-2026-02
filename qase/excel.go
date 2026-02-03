package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// readExcelFile reads test cases from Excel file (.xlsx or .xls)
func readExcelFile(filename string) ([]TestCase, error) {
	f, err := excelize.OpenFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open Excel file: %w", err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			fmt.Printf("Warning: failed to close Excel file: %v\n", err)
		}
	}()

	// Get the first sheet name
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("Excel file has no sheets")
	}

	sheetName := sheets[0]
	fmt.Printf("Reading from sheet: %s\n", sheetName)

	// Read all rows
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("failed to read rows: %w", err)
	}

	if len(rows) < 2 {
		return nil, fmt.Errorf("Excel file must have at least 2 rows (header + data)")
	}

	// Parse header row to get column mapping
	header := rows[0]
	columnMap := mapExcelColumns(header)

	fmt.Printf("Found columns: %v\n", getColumnNames(header))

	// Parse data rows
	var testCases []TestCase
	for i, row := range rows[1:] {
		tc, err := parseExcelRow(row, columnMap)
		if err != nil {
			fmt.Printf("Warning: skipping row %d: %v\n", i+2, err)
			continue
		}
		testCases = append(testCases, tc)
	}

	fmt.Printf("Successfully read %d test case(s) from Excel file\n", len(testCases))
	return testCases, nil
}

// mapExcelColumns creates a mapping of column names to their indices
func mapExcelColumns(header []string) map[string]int {
	columnMap := make(map[string]int)
	
	for i, col := range header {
		// Normalize column name (lowercase, trim spaces)
		normalized := strings.ToLower(strings.TrimSpace(col))
		columnMap[normalized] = i
	}
	
	return columnMap
}

// getColumnNames returns column names for display
func getColumnNames(header []string) []string {
	names := make([]string, len(header))
	for i, col := range header {
		names[i] = strings.TrimSpace(col)
	}
	return names
}

// parseExcelRow parses a single Excel row into a TestCase
func parseExcelRow(row []string, columnMap map[string]int) (TestCase, error) {
	tc := TestCase{}

	// Helper function to get cell value safely
	getCell := func(colName string) string {
		if idx, ok := columnMap[colName]; ok && idx < len(row) {
			return strings.TrimSpace(row[idx])
		}
		return ""
	}

	// Helper function to get integer value
	getIntCell := func(colName string) int {
		val := getCell(colName)
		if val == "" {
			return 0
		}
		num, err := strconv.Atoi(val)
		if err != nil {
			return 0
		}
		return num
	}

	// Required field: Title
	tc.Title = getCell("title")
	if tc.Title == "" {
		return tc, fmt.Errorf("title is required")
	}

	// Optional fields - try multiple possible column names
	tc.Description = getCell("description")
	if tc.Description == "" {
		tc.Description = getCell("desc")
	}

	tc.Preconditions = getCell("preconditions")
	if tc.Preconditions == "" {
		tc.Preconditions = getCell("precondition")
	}

	tc.Postconditions = getCell("postconditions")
	if tc.Postconditions == "" {
		tc.Postconditions = getCell("postcondition")
	}

	// Numeric fields
	tc.Severity = getIntCell("severity")
	tc.Priority = getIntCell("priority")
	tc.SuiteID = getIntCell("suite_id")
	if tc.SuiteID == 0 {
		tc.SuiteID = getIntCell("suite")
	}

	tc.Type = getIntCell("type")
	tc.Behavior = getIntCell("behavior")
	tc.Automation = getIntCell("automation")
	tc.MilestoneID = getIntCell("milestone_id")
	if tc.MilestoneID == 0 {
		tc.MilestoneID = getIntCell("milestone")
	}

	// Status
	tc.Status = getCell("status")

	// Tags - support comma-separated values
	tagsStr := getCell("tags")
	if tagsStr != "" {
		tags := strings.Split(tagsStr, ",")
		for _, tag := range tags {
			trimmed := strings.TrimSpace(tag)
			if trimmed != "" {
				tc.Tags = append(tc.Tags, trimmed)
			}
		}
	}

	// Parse steps if present (format: step1_action, step1_expected, step2_action, step2_expected, etc.)
	tc.Steps = parseStepsFromRow(row, columnMap)

	return tc, nil
}

// parseStepsFromRow extracts test steps from Excel columns
func parseStepsFromRow(row []string, columnMap map[string]int) []Step {
	var steps []Step

	// Look for step columns with pattern: step1_action, step1_expected, step2_action, etc.
	for i := 1; i <= 20; i++ { // Support up to 20 steps
		actionCol := fmt.Sprintf("step%d_action", i)
		expectedCol := fmt.Sprintf("step%d_expected", i)
		dataCol := fmt.Sprintf("step%d_data", i)

		actionIdx, hasAction := columnMap[actionCol]
		expectedIdx, hasExpected := columnMap[expectedCol]

		if !hasAction {
			break // No more steps
		}

		action := ""
		if actionIdx < len(row) {
			action = strings.TrimSpace(row[actionIdx])
		}

		if action == "" {
			break // Empty action means no more steps
		}

		step := Step{
			Position: i,
			Action:   action,
		}

		if hasExpected && expectedIdx < len(row) {
			step.ExpectedResult = strings.TrimSpace(row[expectedIdx])
		}

		if dataIdx, hasData := columnMap[dataCol]; hasData && dataIdx < len(row) {
			step.Data = strings.TrimSpace(row[dataIdx])
		}

		steps = append(steps, step)
	}

	return steps
}
