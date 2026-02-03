package main

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

// CreateExcelTemplate creates a template Excel file with all supported columns
func CreateExcelTemplate(filename string) error {
	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			fmt.Printf("Warning: failed to close file: %v\n", err)
		}
	}()

	sheet := "TestCases"
	index, err := f.NewSheet(sheet)
	if err != nil {
		return fmt.Errorf("failed to create sheet: %w", err)
	}

	// Set column headers
	headers := []string{
		"title", "description", "preconditions", "postconditions",
		"severity", "priority", "type", "behavior", "automation", "status",
		"suite_id", "milestone_id", "tags",
		"step1_action", "step1_expected", "step1_data",
		"step2_action", "step2_expected", "step2_data",
		"step3_action", "step3_expected", "step3_data",
	}

	// Write headers
	for i, header := range headers {
		cell := fmt.Sprintf("%s1", getColumnLetter(i))
		f.SetCellValue(sheet, cell, header)
	}

	// Add example data row
	exampleRow := []interface{}{
		"Login with valid credentials",                              // title
		"Test that users can successfully log in",                   // description
		"User account exists and is active",                         // preconditions
		"User is logged in and redirected to dashboard",             // postconditions
		1,                                                           // severity (1=blocker)
		1,                                                           // priority (1=high)
		0,                                                           // type
		0,                                                           // behavior
		0,                                                           // automation
		"",                                                          // status
		1,                                                           // suite_id
		0,                                                           // milestone_id
		"authentication, login, smoke",                              // tags
		"Navigate to login page",                                    // step1_action
		"Login form is displayed",                                   // step1_expected
		"",                                                          // step1_data
		"Enter valid username and password",                         // step2_action
		"Credentials are accepted",                                  // step2_expected
		"user: test@example.com, pass: Test123!",                   // step2_data
		"Click login button",                                        // step3_action
		"User is logged in and redirected to dashboard",            // step3_expected
		"",                                                          // step3_data
	}

	for i, value := range exampleRow {
		cell := fmt.Sprintf("%s2", getColumnLetter(i))
		f.SetCellValue(sheet, cell, value)
	}

	// Set column widths for better readability
	f.SetColWidth(sheet, "A", "A", 30)  // title
	f.SetColWidth(sheet, "B", "D", 40)  // description, preconditions, postconditions
	f.SetColWidth(sheet, "E", "M", 12)  // numeric and short text fields
	f.SetColWidth(sheet, "N", "V", 35)  // step columns

	// Style the header row
	styleID, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold: true,
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"#4472C4"},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
	})
	if err != nil {
		return fmt.Errorf("failed to create style: %w", err)
	}

	// Apply style to header row
	for i := range headers {
		cell := fmt.Sprintf("%s1", getColumnLetter(i))
		f.SetCellStyle(sheet, cell, cell, styleID)
	}

	// Set active sheet
	f.SetActiveSheet(index)

	// Delete default Sheet1 if it exists
	idx, err := f.GetSheetIndex("Sheet1")
	if err == nil && idx >= 0 {
		f.DeleteSheet("Sheet1")
	}

	// Save the file
	if err := f.SaveAs(filename); err != nil {
		return fmt.Errorf("failed to save file: %w", err)
	}

	fmt.Printf("✓ Template created: %s\n", filename)
	return nil
}

// getColumnLetter converts column index (0-based) to Excel column letter
func getColumnLetter(index int) string {
	result := ""
	index++ // Convert to 1-based
	for index > 0 {
		index--
		result = string(rune('A'+(index%26))) + result
		index /= 26
	}
	return result
}
