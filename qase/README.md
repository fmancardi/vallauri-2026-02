# Qase Test Case Creator

A command-line tool written in Go for creating test cases in Qase.io via their API.

## Features

- ✅ Create test cases via command line arguments
- ✅ Bulk create test cases from **JSON file**
- ✅ Bulk create test cases from **Excel file** (.xlsx, .xls)
- ✅ **Automatic file type detection** - just specify the file!
- ✅ **Generate Excel template** with one command
- ✅ **Environment variable support** for API token (QASE_API_TOKEN)
- ✅ Support for all major test case attributes
- ✅ Support for test steps (up to 20 steps per test case)
- ✅ Detailed error handling and reporting
- ✅ Minimal dependencies (only excelize for Excel support)

## Prerequisites

- Go 1.21 or higher
- A Qase.io account
- Qase API token (get from: Settings → API Tokens in Qase.io)

## Installation

### Option 1: Build from source

```bash
cd c:\development\vallauri2026

# Windows
.\build.bat

# Linux/Mac
chmod +x build.sh
./build.sh
```

### Option 2: Manual build

```bash
cd c:\development\vallauri2026
go build -o qase-test-creator.exe
```

### Quick test (without building)

```bash
go run . -api-token YOUR_TOKEN -project PROJ -title "Test"
```

## API Token Configuration

You can provide the Qase API token in two ways:

### Option 1: Command Line (Recommended for one-time use)
```bash
qase-test-creator.exe -api-token YOUR_TOKEN -project DEMO -file tests.xlsx
```

### Option 2: Environment Variable (Recommended for regular use)

**Windows (CMD):**
```cmd
set QASE_API_TOKEN=your_token_here
qase-test-creator.exe -project DEMO -file tests.xlsx
```

**Windows (PowerShell):**
```powershell
$env:QASE_API_TOKEN="your_token_here"
qase-test-creator.exe -project DEMO -file tests.xlsx
```

**Linux/Mac:**
```bash
export QASE_API_TOKEN=your_token_here
qase-test-creator.exe -project DEMO -file tests.xlsx
```

**Permanent (Linux/Mac) - Add to ~/.bashrc or ~/.zshrc:**
```bash
export QASE_API_TOKEN=your_token_here
```

## Quick Start

### 1. Set API Token (One Time)

```bash
# Windows (PowerShell)
$env:QASE_API_TOKEN="your_token_here"

# Linux/Mac
export QASE_API_TOKEN=your_token_here
```

### 2. Generate Excel Template

```bash
qase-test-creator.exe -create-template my-tests.xlsx
```

This creates a pre-formatted Excel file with:
- All supported columns
- Example test case with steps
- Color-coded headers
- Proper column widths

### 3. Edit the Template

Open `my-tests.xlsx` in Excel, add your test cases, save.

### 4. Import to Qase

```bash
qase-test-creator.exe -project DEMO -file my-tests.xlsx
```

That's it! 🎉

## Usage

### Basic Syntax

```bash
qase-test-creator [OPTIONS]
```

### Required Options

- `-api-token` - Your Qase API token (or set QASE_API_TOKEN env variable)
- `-project` - Project code in Qase (required for creating test cases)

### Method 1: Generate Excel Template

```bash
qase-test-creator.exe -create-template template.xlsx
```

Creates a ready-to-use Excel template with all supported fields.

### Method 2: Single Test Case via Command Line

Create a single test case by providing attributes as command-line flags:

```bash
qase-test-creator.exe \
  -api-token YOUR_API_TOKEN \
  -project DEMO \
  -title "Login with valid credentials" \
  -description "Test successful login flow" \
  -preconditions "User account exists and is active" \
  -postconditions "User is logged in and redirected to dashboard" \
  -severity 1 \
  -priority 1 \
  -suite 1
```

Or with environment variable:

```bash
export QASE_API_TOKEN=your_token
qase-test-creator.exe \
  -project DEMO \
  -title "Login with valid credentials" \
  -severity 1 \
  -priority 1
```

### Method 3: Bulk Import from Excel

**The tool automatically detects .xlsx and .xls files:**

```bash
# With command line token
qase-test-creator.exe -api-token YOUR_TOKEN -project DEMO -file tests.xlsx

# With environment variable
export QASE_API_TOKEN=your_token
qase-test-creator.exe -project DEMO -file tests.xlsx
```

### Method 4: Bulk Import from JSON

**The tool automatically detects .json files:**

```bash
# With command line token
qase-test-creator.exe -api-token YOUR_TOKEN -project DEMO -file tests.json

# With environment variable
qase-test-creator.exe -project DEMO -file tests.json
```

## Excel File Format

### Supported Columns

The Excel reader supports all these columns (case-insensitive):

#### Required Column
- **title** - Test case title (required)

#### Basic Information
- **description** (or **desc**) - Test case description
- **preconditions** (or **precondition**) - What must be true before test
- **postconditions** (or **postcondition**) - Expected state after test
- **status** - Test case status

#### Classification
- **severity** - Severity level (1-4)
  - 1 = Blocker
  - 2 = Critical
  - 3 = Major
  - 4 = Normal
- **priority** - Priority level (1-4)
  - 1 = High
  - 2 = Medium
  - 3 = Low
  - 4 = Not set
- **type** - Test case type ID
- **behavior** - Behavior type ID
- **automation** - Automation status ID

#### Organization
- **suite_id** (or **suite**) - Test suite ID
- **milestone_id** (or **milestone**) - Milestone ID
- **tags** - Comma-separated tags (e.g., "login, auth, smoke")

#### Test Steps
For each step (supports up to 20 steps):
- **step1_action** - What to do
- **step1_expected** - Expected result
- **step1_data** - Test data (optional)
- **step2_action**, **step2_expected**, **step2_data**
- ... and so on up to step20

### Example Excel Structure

| title | description | severity | priority | suite_id | tags | step1_action | step1_expected | step2_action | step2_expected |
|-------|-------------|----------|----------|----------|------|--------------|----------------|--------------|----------------|
| Login test | Verify login | 1 | 1 | 1 | auth,login | Open login page | Page loads | Enter credentials | Login success |

### Flexible Column Names

The tool accepts alternative column names:
- `description` OR `desc`
- `preconditions` OR `precondition`
- `postconditions` OR `postcondition`
- `suite_id` OR `suite`
- `milestone_id` OR `milestone`

All column names are **case-insensitive** (Title, TITLE, title all work).

## Command Line Options

### Template Generation

| Option | Description | Example |
|--------|-------------|---------|
| `-create-template` | Create Excel template file | `-create-template my-template.xlsx` |

### Test Case Creation

#### Required Parameters

| Option | Description | Example |
|--------|-------------|---------|
| `-api-token` | Qase API token (or use QASE_API_TOKEN env var) | `-api-token abc123...` |
| `-project` | Project code | `-project DEMO` |

#### Optional Parameters

| Option | Description | Values | Example |
|--------|-------------|--------|---------|
| `-file` | Input file (JSON or Excel) | File path | `-file tests.xlsx` |
| `-title` | Test case title | String | `-title "Login test"` |
| `-description` | Test description | String | `-description "Verify login"` |
| `-preconditions` | Test preconditions | String | `-preconditions "User exists"` |
| `-postconditions` | Test postconditions | String | `-postconditions "User logged in"` |
| `-severity` | Test severity | 1-4 | `-severity 1` |
| `-priority` | Test priority | 1-4 | `-priority 1` |
| `-suite` | Test suite ID | Integer | `-suite 5` |

## JSON File Format

The JSON file should contain an array of test case objects:

```json
[
  {
    "title": "Login with valid credentials",
    "description": "Test that users can successfully log in",
    "preconditions": "User account exists and is active",
    "postconditions": "User is logged in",
    "severity": 1,
    "priority": 1,
    "suite_id": 1,
    "tags": ["authentication", "login", "smoke"],
    "steps": [
      {
        "position": 1,
        "action": "Navigate to login page",
        "expected_result": "Login form is displayed"
      },
      {
        "position": 2,
        "action": "Enter valid username",
        "expected_result": "Username is accepted"
      }
    ]
  }
]
```

### Supported JSON Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `title` | string | ✅ Yes | Test case title |
| `description` | string | No | Test case description |
| `preconditions` | string | No | Preconditions for the test |
| `postconditions` | string | No | Expected state after test |
| `severity` | integer | No | Severity level (1-4) |
| `priority` | integer | No | Priority level (1-4) |
| `type` | integer | No | Test case type |
| `behavior` | integer | No | Test behavior type |
| `automation` | integer | No | Automation status |
| `status` | string | No | Test case status |
| `suite_id` | integer | No | Suite ID |
| `milestone_id` | integer | No | Milestone ID |
| `steps` | array | No | Test steps (see below) |
| `tags` | array | No | Array of tag strings |
| `attachments` | array | No | Array of attachment IDs |
| `custom_fields` | array | No | Custom field values |

### Step Object Format

```json
{
  "position": 1,
  "action": "Click the button",
  "expected_result": "Button responds",
  "data": "Optional test data"
}
```

## Examples

### Example 1: Create Excel Template

```bash
qase-test-creator.exe -create-template my-tests.xlsx
```

### Example 2: Import from Excel (with environment variable)

```bash
# Set token once
export QASE_API_TOKEN=abc123

# Import
qase-test-creator.exe -project MYAPP -file my-tests.xlsx
```

Output:
```
Detected file type: .xlsx
Reading from sheet: TestCases
Found columns: [title description preconditions ...]
Successfully read 5 test case(s) from Excel file

Creating 5 test case(s) in project MYAPP...
================================================
✓ Created test case: Login with valid credentials (ID: 101)
✓ Created test case: Login with invalid password (ID: 102)
✓ Created test case: Password reset functionality (ID: 103)
✓ Created test case: User registration (ID: 104)
✓ Created test case: Logout functionality (ID: 105)
================================================
Total: 5 | Success: 5 | Failed: 0
```

### Example 3: Import from Excel (with command line token)

```bash
qase-test-creator.exe -api-token abc123 -project MYAPP -file tests.xlsx
```

### Example 4: Import from JSON

```bash
qase-test-creator.exe -api-token abc123 -project MYAPP -file tests.json
```

### Example 5: Simple Command Line Test

```bash
qase-test-creator.exe -api-token abc123 -project MYAPP -title "Verify homepage loads" -severity 3 -priority 2
```

### Example 6: With Environment Variable

```bash
# Windows PowerShell
$env:QASE_API_TOKEN="abc123"
qase-test-creator.exe -project MYAPP -title "User registration flow" -severity 1 -priority 1 -suite 3
```

## How It Works

### Automatic File Type Detection

The tool automatically detects the file type based on extension:

```
.json  → JSON reader
.xlsx  → Excel reader
.xls   → Excel reader
other  → Error (unsupported format)
```

No need to specify the file type - just provide the filename!

### API Token Priority

The tool looks for the API token in this order:
1. **Command line flag** (`-api-token`)
2. **Environment variable** (`QASE_API_TOKEN`)
3. **Error** if neither is provided

This allows flexibility:
- Use `-api-token` for one-time operations
- Use `QASE_API_TOKEN` env variable for regular use

### Excel Reading Process

1. Opens the first sheet in the workbook
2. Reads the header row to map column names
3. Processes each data row:
   - Validates required fields (title)
   - Maps columns (case-insensitive, supports alternatives)
   - Parses test steps (step1_action, step2_action, etc.)
   - Splits comma-separated tags
4. Returns array of test cases ready for API

### Error Handling

The tool provides detailed error messages:

**Token Issues:**
- `Error: API token is required`
- `Provide via -api-token flag or set QASE_API_TOKEN environment variable`

**File Issues:**
- `file does not exist: tests.xlsx`
- `unsupported file format: .csv (supported: .json, .xlsx, .xls)`

**Excel Issues:**
- `Excel file has no sheets`
- `Excel file must have at least 2 rows (header + data)`
- `Warning: skipping row 3: title is required`

**API Issues:**
- `Error: Project code is required (-project)`
- `✗ Error creating test case 1 (Login test): API error: Invalid project code`

## Troubleshooting

### Build Issues

**"excelize not found" error:**
```bash
go mod tidy
go build
```

### Token Configuration

**"API token is required" error:**

Option 1 - Use command line:
```bash
qase-test-creator.exe -api-token YOUR_TOKEN -project PROJ -file tests.xlsx
```

Option 2 - Set environment variable:
```bash
# Windows (CMD)
set QASE_API_TOKEN=YOUR_TOKEN
qase-test-creator.exe -project PROJ -file tests.xlsx

# Windows (PowerShell)
$env:QASE_API_TOKEN="YOUR_TOKEN"
qase-test-creator.exe -project PROJ -file tests.xlsx

# Linux/Mac
export QASE_API_TOKEN=YOUR_TOKEN
qase-test-creator.exe -project PROJ -file tests.xlsx
```

**Check if environment variable is set:**
```bash
# Windows (CMD)
echo %QASE_API_TOKEN%

# Windows (PowerShell)
$env:QASE_API_TOKEN

# Linux/Mac
echo $QASE_API_TOKEN
```

### Template Creation

**"Failed to create template" error:**
- Check write permissions in the directory
- Make sure the filename ends with .xlsx
- Close Excel if the file is already open

### Excel Import Issues

**"Title is required" warning:**
- Check that your Excel file has a `title` column
- Make sure the title cells are not empty
- Column names are case-insensitive but must be spelled correctly

**Steps not importing:**
- Columns must follow naming pattern: `step1_action`, `step1_expected`
- Steps must be numbered sequentially (1, 2, 3...)
- Empty action fields will stop step parsing

**Tags not splitting:**
- Use comma separator: `tag1, tag2, tag3`
- Spaces around commas are automatically trimmed

### API Issues

**"API returned unsuccessful status" error:**

This usually means:
1. Invalid API token - check your token in Qase.io settings
2. Invalid project code - verify the project code exists
3. Missing required fields - ensure `title` is provided
4. Permission issues - verify your API token has write access

**Rate limiting:**
- The tool creates test cases sequentially
- If you hit rate limits, reduce batch size
- Wait a few minutes between large imports

### File Format Issues

**Excel file not recognized:**
- Make sure file extension is .xlsx or .xls
- File must not be corrupted
- File must have at least one sheet with data

**JSON parsing errors:**
- Ensure your JSON file is valid (use a JSON validator)
- Check that all strings are properly quoted
- Verify array syntax with square brackets `[]`
- Make sure commas are in the right places

## Tips & Best Practices

### API Token Management

**For Development/Testing:**
```bash
# Use command line for occasional use
qase-test-creator.exe -api-token YOUR_TOKEN -project DEMO -file tests.xlsx
```

**For Regular Use:**
```bash
# Set environment variable once (Linux/Mac)
echo 'export QASE_API_TOKEN=your_token' >> ~/.bashrc
source ~/.bashrc

# Or for current session only
export QASE_API_TOKEN=your_token
qase-test-creator.exe -project DEMO -file tests.xlsx
```

**Security Best Practices:**
- Never commit API tokens to version control
- Use environment variables in CI/CD pipelines
- Rotate tokens regularly
- Use different tokens for different environments

### Excel Template Usage

1. **Start with the template:**
   ```bash
   qase-test-creator.exe -create-template my-tests.xlsx
   ```

2. **Keep the header row:**
   - Don't delete or rename the first row
   - Column order doesn't matter
   - You can hide columns you don't need

3. **Use the example row:**
   - Row 2 has example data
   - Copy it to create similar test cases
   - Delete it before importing if you don't want it

4. **Steps best practices:**
   - Use sequential numbering (step1, step2, step3)
   - Keep actions concise and clear
   - Expected results should be specific and testable
   - Use the data field for test inputs

### Organizing Test Cases

**Use tags effectively:**
```
Tags: smoke, authentication, critical
Tags: regression, ui, payment
Tags: api, integration, backend
```

**Use suite_id to organize:**
- Create suites in Qase first
- Note the suite ID
- Reference it in Excel/JSON

**Severity and Priority:**
- Use severity for technical impact (1=system down, 4=minor)
- Use priority for business urgency (1=must fix now, 4=nice to have)

### Large Imports

For importing hundreds of test cases:

1. **Break into batches:**
   - 50-100 test cases per file
   - Easier to review and fix errors

2. **Test with small batch first:**
   - Create a file with 5 test cases
   - Verify they import correctly
   - Then proceed with full import

3. **Use descriptive filenames:**
   ```
   authentication-tests.xlsx
   payment-flow-tests.xlsx
   ui-regression-tests.xlsx
   ```

## API Reference

This tool uses the Qase.io API v1:
- **API Documentation:** https://developers.qase.io/reference/introduction-to-the-qase-api
- **Authentication:** Token-based via header
- **Endpoint:** `POST https://api.qase.io/v1/case/{project_code}`

## File Structure

```
c:\development\vallauri2026\
├── main.go                    # Main entry point, CLI parsing, file detection
├── client.go                  # Qase API client and data structures
├── api.go                     # API communication functions
├── excel.go                   # Excel file reading and parsing
├── template.go                # Excel template generation
├── go.mod                     # Go module definition
├── go.sum                     # Dependency checksums
├── build.bat                  # Windows build script
├── build.sh                   # Linux/Mac build script
├── example-testcases.json     # Sample JSON test cases
├── sample-tests.xlsx          # Sample Excel test cases (generated)
└── README.md                  # This file
```

## Development

### Running Tests

```bash
go test ./...
```

### Building for Different Platforms

**Windows:**
```bash
GOOS=windows GOARCH=amd64 go build -o qase-test-creator.exe
```

**Linux:**
```bash
GOOS=linux GOARCH=amd64 go build -o qase-test-creator
```

**macOS:**
```bash
GOOS=darwin GOARCH=amd64 go build -o qase-test-creator
```

**macOS ARM (M1/M2):**
```bash
GOOS=darwin GOARCH=arm64 go build -o qase-test-creator
```

## Contributing

Feel free to submit issues or pull requests for improvements.

## License

This project is provided as-is for internal use.

## Support

For Qase.io API questions, consult:
- [Qase API Documentation](https://developers.qase.io/reference/introduction-to-the-qase-api)
- [Qase Support](https://help.qase.io/)

For issues with this tool, check the Troubleshooting section above.

## Changelog

### v1.1.0 (Current)
- ✅ **Changed `-token` to `-api-token`** for clarity
- ✅ **Environment variable support** (QASE_API_TOKEN)
- ✅ Flexible token configuration (command line or env var)

### v1.0.0
- ✅ JSON file import support
- ✅ Excel file import support (.xlsx, .xls)
- ✅ Automatic file type detection
- ✅ Excel template generation
- ✅ Command-line single test case creation
- ✅ Support for test steps (up to 20 per test)
- ✅ Tag support (comma-separated)
- ✅ Comprehensive error handling
- ✅ Detailed progress reporting

---

**Made with ❤️ for efficient test case management**
