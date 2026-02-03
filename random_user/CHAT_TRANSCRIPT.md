# Chat Transcript - Random User API Test Automation Development

## Overview
This document contains the conversation transcript for developing the Go-based API test automation tool for the RandomUser.me API.

## Key Features Implemented

### 1. Initial Application Creation
- Created Go application (`main.go`) to automate API testing
- Implemented CSV parsing to extract test cases
- Added API request building and response verification
- Console output with OK/KO status for each test case

### 2. Help Option (`--help` / `-h`)
- Added comprehensive help/usage information
- Displays command syntax, options, CSV format, and examples
- Updated README with help documentation

### 3. CSV Column Flexibility
- Application accepts CSV files with additional columns beyond the required ones
- Only uses: `title`, `description`, `step1_action`, `step1_expected`
- Automatically ignores other columns (preconditions, postconditions, severity, priority, etc.)
- Case-insensitive column matching

### 4. Build Scripts
- Created `build.bat` for Windows Command Prompt
- Created `build.ps1` for Windows PowerShell
- Created `build.sh` for Linux/macOS/Unix
- Added `.gitignore` to exclude build artifacts

### 5. Custom API URL Support (`--url` / `-u`)
- Added command-line option to specify custom API base URL
- Defaults to `https://randomuser.me/api/` if not specified
- Automatically appends trailing slash if missing

### 6. Test Case Filtering (`--filter` / `-f`)
- Added option to filter test cases by their codes
- Test case code extracted from title (format: `CODE-Title`, e.g., `TC001-Request a single random user` → `TC001`)
- Supports comma-separated list of codes (e.g., `TC001,TC002,TC003`)
- Displays filter information in output header

### 7. Improved Help/Usage Behavior
- When launched with `--help`, `-h`, or without arguments, displays usage without validation errors
- Skips all mandatory argument checks when help is requested
- Exit code 0 for help display (successful operation)

## File Structure

```
random_user/
├── main.go                          # Main application code
├── go.mod                           # Go module file
├── build.bat                        # Windows batch build script
├── build.ps1                        # PowerShell build script
├── build.sh                         # Unix/Linux build script
├── .gitignore                       # Git ignore file
├── README.md                        # Project documentation
├── CHAT_TRANSCRIPT.md               # This file
├── input/
│   └── gemini-vallauri-random-user.csv  # Test cases CSV file
└── specs/
    └── spec03-automate-api.md       # Original specification
```

## Command-Line Options

| Option | Short | Description |
|--------|-------|-------------|
| `--help` | `-h` | Display help information and exit |
| `--url URL` | `-u` | Specify custom API base URL (default: https://randomuser.me/api/) |
| `--filter CODES` | `-f` | Execute only specific test cases by codes (comma-separated) |

## Usage Examples

```bash
# Display help
./random-user-automation.exe --help
./random-user-automation.exe -h
./random-user-automation.exe

# Run all test cases
./random-user-automation.exe input/gemini-vallauri-random-user.csv

# Run specific test cases
./random-user-automation.exe --filter TC001,TC002 input/gemini-vallauri-random-user.csv

# Use custom API URL
./random-user-automation.exe --url https://api.example.com/v1/ input/test-cases.csv

# Combine options
./random-user-automation.exe --url https://api.example.com/v1/ --filter TC001 input/test-cases.csv
```

## Test Case Format

### CSV Requirements
- **Required columns**: `title`, `description`, `step1_action`, `step1_expected`
- **Optional columns**: Any additional columns are automatically ignored
- **Case-insensitive**: Column names are matched case-insensitively

### Title Format
- Format: `CODE-Title`
- Example: `TC001-Request a single random user`
- Code extraction: Everything before the first dash (`-`)

## Supported API Actions

The application can parse and execute the following API actions from test cases:

1. Basic requests: "Call the API without any parameters"
2. Results parameter: "Call the API with results=20"
3. Gender filter: "Call the API with gender=male" or "gender=female"
4. Nationality filter: "Call the API with nat=us"
5. Multiple nationalities: "Call the API with nat=us,fr"
6. Seed parameter: "Call the API with seed=abc" (for repeatable results)
7. Combined parameters: "Call the API with results=15 and gender=female"
8. Invalid parameters: "Call the API with results=abc" (error handling tests)

## Output Format

The application provides detailed console output:

```
=================================================================================
Random User API Test Automation
=================================================================================
Filter: TC001,TC002
Total test cases: 2

[1/2] TC001-Request a single random user
  Description: Request a single random user
  Action: Call the API without any parameters.
  Status: ✓ OK

[2/2] TC002-Request a specific number of users
  Description: Request a specific number of users
  Action: Call the API with results=20.
  Status: ✓ OK

=================================================================================
Summary: 2 passed, 0 failed, 2 total
=================================================================================
```

## Implementation Details

### Test Case Code Extraction
```go
func extractTestCaseCode(title string) string {
    parts := strings.SplitN(title, "-", 2)
    if len(parts) > 0 {
        return strings.TrimSpace(parts[0])
    }
    return ""
}
```

### Filtering Logic
```go
func filterTestCases(testCases []TestCase, filterCodes string) []TestCase {
    codes := strings.Split(filterCodes, ",")
    codeMap := make(map[string]bool)
    for _, code := range codes {
        codeMap[strings.TrimSpace(code)] = true
    }
    
    var filtered []TestCase
    for _, tc := range testCases {
        testCode := extractTestCaseCode(tc.Title)
        if codeMap[testCode] {
            filtered = append(filtered, tc)
        }
    }
    return filtered
}
```

## Development Timeline

1. **Initial Implementation**: Created Go application with CSV parsing and API testing
2. **Help Option**: Added `--help` flag with comprehensive usage information
3. **CSV Flexibility**: Enhanced CSV parser to handle additional columns
4. **Build Scripts**: Created cross-platform build scripts
5. **Custom URL**: Added `--url` option for custom API endpoints
6. **Test Filtering**: Added `--filter` option for selective test execution
7. **Help Behavior**: Fixed help display to skip validation when showing usage

## Notes

- All features use only Go standard library (no external dependencies)
- Application is thread-safe and handles errors gracefully
- Exit codes: 0 for success, 1 for errors
- Help display always exits with code 0 (successful operation)
