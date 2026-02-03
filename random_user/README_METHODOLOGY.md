# Test Cases for RandomUser.me Application

This document outlines the criteria and methodology used to generate the GUI-centric test cases for the RandomUser.me application, as specified in `specs/spec02.md`.

## Goal

The primary goal was to create a set of user-focused test cases that validate the application's behavior through its Graphical User Interface (GUI). The emphasis was on simulating how a "normal user" would interact with the application, rather than performing technical API-level validations.

## Application Overview

The application interacts with the `randomuser.me` API to display randomly generated user profiles. Key functionalities include:
*   Displaying a single random user on page load.
*   Navigating between multiple loaded users.
*   Adjusting the number of users to load via a slider control.
*   Filtering users by gender (Male, Female, All) using radio buttons.
*   Filtering users by nationality using checkboxes.
*   The application is expected to be responsive for various screen sizes.

## Test Case Generation Criteria

Test cases were designed to cover the main user flows and functionalities of the application. They are categorized based on the feature they primarily test, with some cases exploring combinations of features.

### Categories of Test Cases:

1.  **Initial Load (IL)**:
    *   Verifying that a random user is displayed upon initial access to the application.
    *   Confirming the default states of all filter controls (slider, gender, nationality checkboxes).

2.  **Navigation (NAV)**:
    *   Testing the functionality of "Next" and "Previous" buttons to cycle through loaded users.
    *   Checking boundary conditions for navigation (e.g., clicking "Previous" at the first user or "Next" at the last user).

3.  **Number of Records Slider (SLD)**:
    *   Validating that changing the slider value correctly updates the number of users available for navigation.
    *   Ensuring the displayed user changes after adjusting the slider.
    *   Verifying that the navigation range adapts to the new slider setting.

4.  **Gender Filter (GEN)**:
    *   Testing the selection of "Male", "Female", and "All" gender options.
    *   Confirming that only users matching the selected gender are displayed and navigable.

5.  **Nationality Filter (NAT)**:
    *   Testing the ability to filter by a single nationality.
    *   Testing the ability to filter by multiple nationalities.
    *   Investigating the behavior when all nationality checkboxes are deselected (to be clarified during actual testing if not explicitly defined).

6.  **Combinations (COMB)**:
    *   Verifying the correct interaction and filtering when multiple controls are used together (e.g., slider + gender filter, gender + nationality filter, or all three combined).

7.  **Responsiveness (RESP)**:
    *   A manual test case to ensure the application's layout adapts correctly to different screen sizes, providing a good user experience on mobile devices.

## Test Case Structure

Each test case in `uat-random-user.xlsx` adheres to the following structure and default values:

*   **title**: Unique identifier (e.g., `TC-IL-001 - Verify initial page load displays a random user`)
*   **description**: A brief explanation of what the test case validates.
*   **preconditions**: Empty string (as per requirements).
*   **postconditions**: Empty string (as per requirements).
*   **severity**: `1` (as per requirements).
*   **priority**: `1` (as per requirements).
*   **type**: `1` (as per requirements).
*   **behavior**: `0` (as per requirements).
*   **automation**: `0` (as per requirements).
*   **status**: Empty string (as per requirements).
*   **suite_id**: `1` (as per requirements).
*   **milestone_id**: Empty string (as per requirements).
*   **tags**: `randomuserGUI` (as per requirements).
*   **step1_action**: The user action to perform.
*   **step1_expected**: The expected outcome after performing the action.

## Unique Test Case Codes

Each test case title is prefixed with a unique code generated using the format `TC-<Category Abbreviation>-<Sequential Number>`.
*   `IL`: Initial Load
*   `NAV`: Navigation
*   `SLD`: Slider
*   `GEN`: Gender
*   `NAT`: Nationality
*   `COMB`: Combinations
*   `RESP`: Responsiveness

This systematic approach ensures comprehensive coverage of the application's GUI functionalities from a user's perspective.

## API Test Automation

This project includes a Go-based test automation tool that executes API-level test cases automatically. The automation tool reads test cases from a CSV file and validates the RandomUser.me API responses.

### Overview

The automation tool (`main.go`) is designed to:
- Parse test cases from a CSV file containing API test specifications
- Execute HTTP requests to the RandomUser.me API based on test case actions
- Verify API responses against expected results
- Report test execution status (OK/KO) for each test case

### Prerequisites

- Go 1.21 or higher installed on your system
- Internet connection to access the RandomUser.me API

### Installation

1. Ensure Go is installed:
   ```bash
   go version
   ```

2. Navigate to the project directory:
   ```bash
   cd random_user
   ```

3. The project uses only standard library packages, so no additional dependencies need to be installed.

### Building the Application

You can build the application using one of the provided build scripts:

**Windows (Command Prompt):**
```cmd
build.bat
```

**Windows (PowerShell):**
```powershell
.\build.ps1
```

**Linux/macOS/Unix:**
```bash
chmod +x build.sh
./build.sh
```

**Manual build:**
```bash
go build -o random-user-automation main.go
```

On Windows, this creates `random-user-automation.exe`. On Linux/macOS, it creates `random-user-automation`.

### Usage

Run the automation tool with the CSV file path as an argument:

```bash
go run main.go input/gemini-vallauri-random-user.csv
```

Or build and run the executable:

```bash
go build -o random-user-automation main.go
./random-user-automation input/gemini-vallauri-random-user.csv
```

**Specify a custom API URL:**

```bash
go run main.go --url https://api.example.com/v1/ input/gemini-vallauri-random-user.csv
# or
./random-user-automation -u https://api.example.com/v1/ input/gemini-vallauri-random-user.csv
```

If no URL is specified, the tool defaults to `https://randomuser.me/api/`.

**Display help information:**

```bash
go run main.go --help
# or
go run main.go -h
# or
./random-user-automation --help
```

### Command-Line Options

- `-h, --help`: Display help information and exit
- `-u, --url URL`: Specify a custom API base URL to test (default: `https://randomuser.me/api/`)
- `-f, --filter CODES`: Execute only specific test cases by their codes (comma-separated list)

**Test Case Code Format:**
The test case code is extracted from the title field. The title format is: `CODE-Title`
- Example: `TC001-Request a single random user` → Code: `TC001`
- Example: `TC002-Request a specific number of users` → Code: `TC002`

**Examples:**
```bash
# Run all test cases with default API URL
./random-user-automation input/test-cases.csv

# Run only specific test cases (TC001 and TC002)
./random-user-automation --filter TC001,TC002 input/test-cases.csv

# Use custom API URL with filtered test cases
./random-user-automation --url https://api.example.com/v1/ --filter TC001 input/test-cases.csv

# Run a single test case
./random-user-automation --filter TC003 input/test-cases.csv

# Display help
./random-user-automation --help
```

The `--help` (or `-h`) option displays comprehensive usage information, including:
- Command syntax and arguments
- CSV file format requirements
- Supported API actions
- Output format explanation
- Example commands

### CSV File Format

The CSV file must contain the following columns (case-insensitive):
- `title`: Test case title/identifier
- `description`: Test case description
- `step1_action`: The API action to perform (e.g., "Call the API with results=20")
- `step1_expected`: The expected result (e.g., "The API returns 20 users")

**Important:** The CSV file may contain additional columns (e.g., `preconditions`, `postconditions`, `severity`, `priority`, `type`, `behavior`, `automation`, `status`, `suite_id`, `milestone_id`, `tags`, etc.). These additional columns are automatically ignored - the application only uses the four required columns listed above. This allows you to use CSV files exported from test management tools that include extra metadata columns.

### Supported Test Actions

The automation tool can parse and execute the following API actions:

1. **Basic requests**: "Call the API without any parameters"
2. **Results parameter**: "Call the API with results=20"
3. **Gender filter**: "Call the API with gender=male" or "gender=female"
4. **Nationality filter**: "Call the API with nat=us"
5. **Multiple nationalities**: "Call the API with nat=us,fr"
6. **Seed parameter**: "Call the API with seed=abc" (for repeatable results)
7. **Combined parameters**: "Call the API with results=15 and gender=female"
8. **Invalid parameters**: "Call the API with results=abc" (error handling tests)

### Expected Results Verification

The tool verifies the following expected outcomes:

- **Results count**: Validates the number of users returned matches the expected count
- **Gender filtering**: Verifies all returned users match the specified gender
- **Nationality filtering**: Validates users have the expected nationality(ies)
- **Seed repeatability**: For seed tests, verifies that the same seed produces the same results
- **Error handling**: Validates graceful handling of invalid parameters

### Output Format

The tool provides detailed console output for each test case:

```
================================================================================
Random User API Test Automation
================================================================================
Total test cases: 10

[1/10] TC001-Request a single random user
  Description: Request a single random user
  Action: Call the API without any parameters.
  Status: ✓ OK

[2/10] TC002-Request a specific number of users
  Description: Request a specific number of users
  Action: Call the API with results=20.
  Status: ✓ OK
...

================================================================================
Summary: 8 passed, 2 failed, 10 total
================================================================================
```

### Test Status Indicators

- **✓ OK**: Test case passed - API response matches expected results
- **✗ KO**: Test case failed - API response does not match expected results (details provided)

### Limitations

- The tool focuses on API-level validation, not GUI testing
- Some test cases may require manual verification for complex scenarios
- Network timeouts are set to 10 seconds per request
- The tool handles the RandomUser.me API format and may need modifications for other APIs

### Troubleshooting

**Error: "required columns not found in CSV header"**
- Ensure your CSV file has the required columns: `title`, `description`, `step1_action`, `step1_expected`

**Error: "API call failed"**
- Check your internet connection
- Verify the RandomUser.me API is accessible
- Check if the API endpoint has changed

**Test cases showing KO status**
- Review the details provided in the output
- Verify the expected results in the CSV match the actual API behavior
- Some edge cases may require manual verification