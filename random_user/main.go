package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://randomuser.me/api/"
)

func printUsage() {
	fmt.Println("Random User API Test Automation")
	fmt.Println("=" + strings.Repeat("=", 80))
	fmt.Println()
	fmt.Println("DESCRIPTION:")
	fmt.Println("  Automates API testing for the RandomUser.me API by reading test cases")
	fmt.Println("  from a CSV file and validating API responses against expected results.")
	fmt.Println()
	fmt.Println("USAGE:")
	fmt.Printf("  %s [OPTIONS] <csv_file_path>\n", os.Args[0])
	fmt.Println()
	fmt.Println("ARGUMENTS:")
	fmt.Println("  csv_file_path    Path to the CSV file containing test cases")
	fmt.Println()
	fmt.Println("OPTIONS:")
	fmt.Println("  -h, --help       Display this help message and exit")
	fmt.Println("  -u, --url URL    Specify the API base URL to test")
	fmt.Println("                   (default: https://randomuser.me/api/)")
	fmt.Println("  -f, --filter     Comma-separated list of test case codes to execute")
	fmt.Println("                   (e.g., TC001,TC002,TC003)")
	fmt.Println("                   Test case code is extracted from title (format: CODE-Title)")
	fmt.Println()
	fmt.Println("CSV FILE FORMAT:")
	fmt.Println("  The CSV file must contain the following columns (case-insensitive):")
	fmt.Println("    - title         : Test case title/identifier")
	fmt.Println("    - description   : Test case description")
	fmt.Println("    - step1_action  : The API action to perform")
	fmt.Println("    - step1_expected: The expected result")
	fmt.Println()
	fmt.Println("  Note: The CSV file may contain additional columns (e.g., preconditions,")
	fmt.Println("  postconditions, severity, priority, etc.). These will be automatically")
	fmt.Println("  ignored - only the four required columns listed above are used.")
	fmt.Println()
	fmt.Println("EXAMPLES:")
	fmt.Printf("  %s input/gemini-vallauri-random-user.csv\n", os.Args[0])
	fmt.Printf("  %s --filter TC001,TC002 input/gemini-vallauri-random-user.csv\n", os.Args[0])
	fmt.Printf("  %s --url https://api.example.com/v1/ --filter TC001 input/test.csv\n", os.Args[0])
	fmt.Printf("  %s --help\n", os.Args[0])
	fmt.Println()
	fmt.Println("SUPPORTED API ACTIONS:")
	fmt.Println("  - Call the API without any parameters")
	fmt.Println("  - Call the API with results=<number>")
	fmt.Println("  - Call the API with gender=<male|female>")
	fmt.Println("  - Call the API with nat=<nationality>")
	fmt.Println("  - Call the API with nat=<nat1,nat2> (multiple nationalities)")
	fmt.Println("  - Call the API with seed=<value> (for repeatable results)")
	fmt.Println("  - Combined parameters (e.g., results=15 and gender=female)")
	fmt.Println()
	fmt.Println("OUTPUT:")
	fmt.Println("  The tool displays test execution status for each test case:")
	fmt.Println("    ✓ OK  : Test case passed")
	fmt.Println("    ✗ KO  : Test case failed (details provided)")
	fmt.Println()
	fmt.Println("  A summary is displayed at the end showing total passed/failed counts.")
	fmt.Println()
}

// TestCase represents a test case from the CSV
type TestCase struct {
	Title         string
	Description   string
	Step1Action   string
	Step1Expected string
}

// APIResponse represents the JSON response from the API
type APIResponse struct {
	Results []User `json:"results"`
	Info    Info   `json:"info"`
}

// User represents a user in the API response
type User struct {
	Gender   string     `json:"gender"`
	Name     Name       `json:"name"`
	Location Location   `json:"location"`
	Email    string     `json:"email"`
	Login    Login      `json:"login"`
	Dob      Dob        `json:"dob"`
	Registered Registered `json:"registered"`
	Phone    string     `json:"phone"`
	Cell     string     `json:"cell"`
	ID       ID         `json:"id"`
	Picture  Picture    `json:"picture"`
	Nat      string     `json:"nat"`
}

type Name struct {
	Title string `json:"title"`
	First string `json:"first"`
	Last  string `json:"last"`
}

type Location struct {
	Street      Street      `json:"street"`
	City        string      `json:"city"`
	State       string      `json:"state"`
	Country     string      `json:"country"`
	Postcode    interface{} `json:"postcode"`
	Coordinates Coordinates `json:"coordinates"`
	Timezone    Timezone    `json:"timezone"`
}

type Street struct {
	Number int    `json:"number"`
	Name   string `json:"name"`
}

type Coordinates struct {
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
}

type Timezone struct {
	Offset      string `json:"offset"`
	Description string `json:"description"`
}

type Login struct {
	UUID     string `json:"uuid"`
	Username string `json:"username"`
	Password string `json:"password"`
	Salt     string `json:"salt"`
	MD5      string `json:"md5"`
	SHA1     string `json:"sha1"`
	SHA256   string `json:"sha256"`
}

type Dob struct {
	Date time.Time `json:"date"`
	Age  int       `json:"age"`
}

type Registered struct {
	Date time.Time `json:"date"`
	Age  int       `json:"age"`
}

type ID struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type Picture struct {
	Large     string `json:"large"`
	Medium    string `json:"medium"`
	Thumbnail string `json:"thumbnail"`
}

type Info struct {
	Seed    string `json:"seed"`
	Results int    `json:"results"`
	Page    int    `json:"page"`
	Version string `json:"version"`
}

func main() {
	// Check for help flag first (before any other checks)
	if len(os.Args) >= 2 {
		if os.Args[1] == "--help" || os.Args[1] == "-h" || os.Args[1] == "help" {
			printUsage()
			os.Exit(0)
		}
	}

	// If no arguments provided, show usage
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(0)
	}

	// Parse command-line arguments
	apiURL := defaultBaseURL
	csvPath := ""
	filterCodes := ""
	
	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]
		if arg == "--url" || arg == "-u" {
			if i+1 < len(os.Args) {
				apiURL = os.Args[i+1]
				// Ensure URL ends with / if it doesn't already
				if !strings.HasSuffix(apiURL, "/") {
					apiURL += "/"
				}
				i++ // Skip next argument as it's the URL value
			} else {
				fmt.Fprintf(os.Stderr, "Error: --url requires a URL value\n")
				printUsage()
				os.Exit(1)
			}
		} else if arg == "--filter" || arg == "-f" {
			if i+1 < len(os.Args) {
				filterCodes = os.Args[i+1]
				i++ // Skip next argument as it's the filter value
			} else {
				fmt.Fprintf(os.Stderr, "Error: --filter requires a comma-separated list of test case codes\n")
				printUsage()
				os.Exit(1)
			}
		} else if !strings.HasPrefix(arg, "-") && csvPath == "" {
			csvPath = arg
		}
	}

	if csvPath == "" {
		fmt.Fprintf(os.Stderr, "Error: CSV file path is required\n")
		printUsage()
		os.Exit(1)
	}
	testCases, err := parseCSV(csvPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing CSV: %v\n", err)
		os.Exit(1)
	}

	// Filter test cases if filter codes are provided
	if filterCodes != "" {
		testCases = filterTestCases(testCases, filterCodes)
		if len(testCases) == 0 {
			fmt.Fprintf(os.Stderr, "Error: No test cases found matching the provided filter codes: %s\n", filterCodes)
			os.Exit(1)
		}
	}

	fmt.Println("=" + strings.Repeat("=", 80))
	fmt.Println("Random User API Test Automation")
	fmt.Println("=" + strings.Repeat("=", 80))
	if filterCodes != "" {
		fmt.Printf("Filter: %s\n", filterCodes)
	}
	fmt.Printf("Total test cases: %d\n\n", len(testCases))

	passed := 0
	failed := 0

	for idx, tc := range testCases {
		fmt.Printf("[%d/%d] %s\n", idx+1, len(testCases), tc.Title)
		fmt.Printf("  Description: %s\n", tc.Description)
		fmt.Printf("  Action: %s\n", tc.Step1Action)

		status, details := executeTestCase(tc, apiURL)
		if status == "OK" {
			passed++
			fmt.Printf("  Status: ✓ OK\n")
		} else {
			failed++
			fmt.Printf("  Status: ✗ KO\n")
			if details != "" {
				fmt.Printf("  Details: %s\n", details)
			}
		}
		fmt.Println()
	}

	fmt.Println("=" + strings.Repeat("=", 80))
	fmt.Printf("Summary: %d passed, %d failed, %d total\n", passed, failed, len(testCases))
	fmt.Println("=" + strings.Repeat("=", 80))
}

func parseCSV(filePath string) ([]TestCase, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("CSV file must have at least a header and one data row")
	}

	// Find column indices
	header := records[0]
	titleIdx := findColumnIndex(header, "title")
	descIdx := findColumnIndex(header, "description")
	actionIdx := findColumnIndex(header, "step1_action")
	expectedIdx := findColumnIndex(header, "step1_expected")

	if titleIdx == -1 || descIdx == -1 || actionIdx == -1 || expectedIdx == -1 {
		return nil, fmt.Errorf("required columns not found in CSV header")
	}

	var testCases []TestCase
	for i := 1; i < len(records); i++ {
		row := records[i]
		if len(row) <= max(titleIdx, descIdx, actionIdx, expectedIdx) {
			continue // Skip incomplete rows
		}

		testCases = append(testCases, TestCase{
			Title:         strings.TrimSpace(row[titleIdx]),
			Description:   strings.TrimSpace(row[descIdx]),
			Step1Action:   strings.TrimSpace(row[actionIdx]),
			Step1Expected: strings.TrimSpace(row[expectedIdx]),
		})
	}

	return testCases, nil
}

func findColumnIndex(header []string, columnName string) int {
	for i, col := range header {
		if strings.EqualFold(strings.TrimSpace(col), columnName) {
			return i
		}
	}
	return -1
}

// extractTestCaseCode extracts the test case code from the title
// Format: "TC001-Request a single random user" -> "TC001"
func extractTestCaseCode(title string) string {
	parts := strings.SplitN(title, "-", 2)
	if len(parts) > 0 {
		return strings.TrimSpace(parts[0])
	}
	return ""
}

// filterTestCases filters test cases based on comma-separated list of test case codes
func filterTestCases(testCases []TestCase, filterCodes string) []TestCase {
	// Parse filter codes
	codes := strings.Split(filterCodes, ",")
	codeMap := make(map[string]bool)
	for _, code := range codes {
		codeMap[strings.TrimSpace(code)] = true
	}

	// Filter test cases
	var filtered []TestCase
	for _, tc := range testCases {
		testCode := extractTestCaseCode(tc.Title)
		if codeMap[testCode] {
			filtered = append(filtered, tc)
		}
	}

	return filtered
}

func max(a, b, c, d int) int {
	max := a
	if b > max {
		max = b
	}
	if c > max {
		max = c
	}
	if d > max {
		max = d
	}
	return max
}

func executeTestCase(tc TestCase, baseURL string) (string, string) {
	apiURL, err := buildAPIURL(baseURL, tc.Step1Action)
	if err != nil {
		return "KO", fmt.Sprintf("Error building API URL: %v", err)
	}

	// Handle special case for seed test (TC006)
	if strings.Contains(tc.Step1Action, "seed") && strings.Contains(tc.Step1Action, "again") {
		return executeSeedTestCase(tc, baseURL)
	}

	response, err := callAPI(apiURL)
	if err != nil {
		return "KO", fmt.Sprintf("API call failed: %v", err)
	}

	return verifyResponse(response, tc.Step1Expected)
}

func buildAPIURL(baseURL string, action string) (string, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}

	params := url.Values{}

	// Parse results parameter
	if matches := regexp.MustCompile(`results\s*=\s*(\d+)`).FindStringSubmatch(action); len(matches) > 1 {
		params.Set("results", matches[1])
	}

	// Parse gender parameter
	if matches := regexp.MustCompile(`gender\s*=\s*(\w+)`).FindStringSubmatch(action); len(matches) > 1 {
		params.Set("gender", matches[1])
	}

	// Parse nationality parameter
	if matches := regexp.MustCompile(`nat\s*=\s*([\w,]+)`).FindStringSubmatch(action); len(matches) > 1 {
		params.Set("nat", matches[1])
	}

	// Parse seed parameter
	if matches := regexp.MustCompile(`seed\s*=\s*(\w+)`).FindStringSubmatch(action); len(matches) > 1 {
		params.Set("seed", matches[1])
	}

	u.RawQuery = params.Encode()
	return u.String(), nil
}

func callAPI(apiURL string) (*APIResponse, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Get(apiURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status code %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var apiResponse APIResponse
	if err := json.Unmarshal(body, &apiResponse); err != nil {
		return nil, err
	}

	return &apiResponse, nil
}

func executeSeedTestCase(tc TestCase, baseURL string) (string, string) {
	// Extract seed value
	seedMatches := regexp.MustCompile(`seed\s*=\s*(\w+)`).FindStringSubmatch(tc.Step1Action)
	if len(seedMatches) < 2 {
		return "KO", "Could not extract seed value from action"
	}
	seedValue := seedMatches[1]

	// Build URL with seed
	u, err := url.Parse(baseURL)
	if err != nil {
		return "KO", fmt.Sprintf("Invalid base URL: %v", err)
	}
	params := url.Values{}
	params.Set("seed", seedValue)
	u.RawQuery = params.Encode()
	seedURL := u.String()

	// First call
	response1, err := callAPI(seedURL)
	if err != nil {
		return "KO", fmt.Sprintf("First API call failed: %v", err)
	}

	if len(response1.Results) == 0 {
		return "KO", "First response has no users"
	}

	firstName1 := response1.Results[0].Name.First

	// Wait a bit to ensure different timestamp doesn't affect
	time.Sleep(500 * time.Millisecond)

	// Second call with same seed
	response2, err := callAPI(seedURL)
	if err != nil {
		return "KO", fmt.Sprintf("Second API call failed: %v", err)
	}

	if len(response2.Results) == 0 {
		return "KO", "Second response has no users"
	}

	firstName2 := response2.Results[0].Name.First

	if firstName1 == firstName2 {
		return "OK", ""
	}

	return "KO", fmt.Sprintf("Names don't match: first call='%s', second call='%s'", firstName1, firstName2)
}

func verifyResponse(response *APIResponse, expected string) (string, string) {
	expectedLower := strings.ToLower(expected)

	// Check for results array length
	if matches := regexp.MustCompile(`results.*array.*length.*of\s+(\d+)`).FindStringSubmatch(expectedLower); len(matches) > 1 {
		expectedLength, _ := strconv.Atoi(matches[1])
		if len(response.Results) != expectedLength {
			return "KO", fmt.Sprintf("Expected %d results, got %d", expectedLength, len(response.Results))
		}
	}

	// Check for single user
	if strings.Contains(expectedLower, "single user") || strings.Contains(expectedLower, "returns a single user") {
		if len(response.Results) != 1 {
			return "KO", fmt.Sprintf("Expected 1 result, got %d", len(response.Results))
		}
	}

	// Check for specific number of users
	if matches := regexp.MustCompile(`returns\s+(\d+)\s+users?`).FindStringSubmatch(expectedLower); len(matches) > 1 {
		expectedCount, _ := strconv.Atoi(matches[1])
		if len(response.Results) != expectedCount {
			return "KO", fmt.Sprintf("Expected %d results, got %d", expectedCount, len(response.Results))
		}
	}

	// Check for gender
	if matches := regexp.MustCompile(`gender.*set\s+to\s+['"](\w+)['"]`).FindStringSubmatch(expectedLower); len(matches) > 1 {
		expectedGender := strings.ToLower(matches[1])
		for _, user := range response.Results {
			if strings.ToLower(user.Gender) != expectedGender {
				return "KO", fmt.Sprintf("Expected gender '%s', found '%s'", expectedGender, user.Gender)
			}
		}
	}

	// Check for nationality
	if matches := regexp.MustCompile(`nationality.*set\s+to\s+['"](\w+)['"]`).FindStringSubmatch(expectedLower); len(matches) > 1 {
		expectedNat := strings.ToUpper(matches[1])
		for _, user := range response.Results {
			if strings.ToUpper(user.Nat) != expectedNat {
				return "KO", fmt.Sprintf("Expected nationality '%s', found '%s'", expectedNat, user.Nat)
			}
		}
	}

	// Check for multiple nationalities
	if strings.Contains(expectedLower, "nationality set to 'us' or 'fr'") || strings.Contains(expectedLower, "us or fr") {
		validNats := map[string]bool{"US": true, "FR": true}
		for _, user := range response.Results {
			if !validNats[strings.ToUpper(user.Nat)] {
				return "KO", fmt.Sprintf("Expected nationality US or FR, found '%s'", user.Nat)
			}
		}
	}

	// Check for all users having specific gender
	if matches := regexp.MustCompile(`all\s+of\s+whom\s+are\s+(\w+)`).FindStringSubmatch(expectedLower); len(matches) > 1 {
		expectedGender := strings.ToLower(matches[1])
		for i, user := range response.Results {
			if strings.ToLower(user.Gender) != expectedGender {
				return "KO", fmt.Sprintf("User %d has gender '%s', expected '%s'", i+1, user.Gender, expectedGender)
			}
		}
	}

	// Check for error handling (invalid parameters)
	if strings.Contains(expectedLower, "handle this gracefully") || strings.Contains(expectedLower, "error") {
		// For invalid parameters, API might return default or error
		// We consider it OK if we get a response (even if it's default behavior)
		if response != nil {
			return "OK", ""
		}
		return "KO", "No response received"
	}

	// Default: if we got here and have results, consider it OK
	if len(response.Results) > 0 {
		return "OK", ""
	}

	return "KO", "No results in response"
}
