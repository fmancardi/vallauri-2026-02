# Example: Creating Test Cases in Qase

## Scenario
Create test cases in **test suite "TSuite 1"** in project with code **"UATGT"**

---

## 🔑 **API Token Configuration**

### Option 1: Environment Variable (Recommended)
```bash
# Windows (CMD)
set QASE_API_TOKEN=your_token_here

# Windows (PowerShell)
$env:QASE_API_TOKEN="your_token_here"

# Linux/Mac
export QASE_API_TOKEN=your_token_here

# Then use without -api-token flag
qase-test-creator.exe -project UATGT -suite 1 -title "Test"
```

### Option 2: Command Line
```bash
qase-test-creator.exe -api-token YOUR_TOKEN -project UATGT -suite 1 -title "Test"
```

---

## 📝 **Command Options**

### **Option 1: Single Test Case (Minimal)**

With environment variable:
```bash
export QASE_API_TOKEN=your_token
qase-test-creator.exe -project UATGT -suite 1 -title "Your Test Case Title"
```

With command line:
```bash
qase-test-creator.exe -api-token YOUR_TOKEN -project UATGT -suite 1 -title "Your Test Case Title"
```

### **Option 2: Single Test Case (Detailed)**

With environment variable:
```bash
export QASE_API_TOKEN=your_token

qase-test-creator.exe ^
  -project UATGT ^
  -suite 1 ^
  -title "Login with valid credentials" ^
  -description "Verify that users can successfully log in with valid username and password" ^
  -preconditions "User account exists and is active" ^
  -postconditions "User is logged in and redirected to dashboard" ^
  -severity 1 ^
  -priority 1
```

With command line token:
```bash
qase-test-creator.exe ^
  -api-token YOUR_TOKEN ^
  -project UATGT ^
  -suite 1 ^
  -title "Login with valid credentials" ^
  -description "Verify that users can successfully log in with valid username and password" ^
  -preconditions "User account exists and is active" ^
  -postconditions "User is logged in and redirected to dashboard" ^
  -severity 1 ^
  -priority 1
```

### **Option 3: From Excel File**

With environment variable:
```bash
# Step 1: Set token
export QASE_API_TOKEN=your_token

# Step 2: Create template
qase-test-creator.exe -create-template uatgt-tests.xlsx

# Step 3: Edit the file in Excel and set suite_id column to 1

# Step 4: Import to Qase
qase-test-creator.exe -project UATGT -file uatgt-tests.xlsx
```

With command line token:
```bash
# Step 1: Create template
qase-test-creator.exe -create-template uatgt-tests.xlsx

# Step 2: Edit the file in Excel and set suite_id column to 1

# Step 3: Import to Qase
qase-test-creator.exe -api-token YOUR_TOKEN -project UATGT -file uatgt-tests.xlsx
```

**Excel File Structure:**
| title | description | suite_id | severity | priority | tags |
|-------|-------------|----------|----------|----------|------|
| Login test | Verify login works | 1 | 1 | 1 | auth,login |
| Logout test | Verify logout works | 1 | 2 | 2 | auth,logout |

### **Option 4: From JSON File**

With environment variable:
```bash
export QASE_API_TOKEN=your_token
qase-test-creator.exe -project UATGT -file uatgt-tests.json
```

With command line token:
```bash
qase-test-creator.exe -api-token YOUR_TOKEN -project UATGT -file uatgt-tests.json
```

**JSON file content (uatgt-tests.json):**
```json
[
  {
    "title": "Login with valid credentials",
    "description": "Verify that users can successfully log in",
    "suite_id": 1,
    "severity": 1,
    "priority": 1,
    "preconditions": "User account exists",
    "postconditions": "User is logged in",
    "tags": ["authentication", "login", "smoke"],
    "steps": [
      {
        "position": 1,
        "action": "Navigate to login page",
        "expected_result": "Login form is displayed"
      },
      {
        "position": 2,
        "action": "Enter valid username and password",
        "expected_result": "Credentials are accepted"
      },
      {
        "position": 3,
        "action": "Click login button",
        "expected_result": "User is logged in and redirected to dashboard"
      }
    ]
  },
  {
    "title": "Login with invalid password",
    "description": "Verify error handling for invalid password",
    "suite_id": 1,
    "severity": 2,
    "priority": 1,
    "tags": ["authentication", "negative"],
    "steps": [
      {
        "position": 1,
        "action": "Navigate to login page",
        "expected_result": "Login form is displayed"
      },
      {
        "position": 2,
        "action": "Enter valid username and invalid password",
        "expected_result": "Password is masked"
      },
      {
        "position": 3,
        "action": "Click login button",
        "expected_result": "Error message is displayed"
      }
    ]
  }
]
```

---

## 🔑 **Important Parameters**

### **Required**
- `-api-token YOUR_TOKEN` **OR** set `QASE_API_TOKEN` environment variable
- `-project UATGT` - The project code
- `-suite 1` - Suite ID (TSuite 1)

### **For Single Test Case**
- `-title "Test title"` - Required
- `-description "Description"` - Optional
- `-severity 1` - Optional (1=blocker, 2=critical, 3=major, 4=normal)
- `-priority 1` - Optional (1=high, 2=medium, 3=low, 4=not set)

### **For File Import**
- `-file filename.xlsx` or `-file filename.json`

---

## 🎯 **Step-by-Step: Excel Method (Recommended)**

### **Step 1: Set API Token (One Time)**

```bash
# Windows (PowerShell) - for current session
$env:QASE_API_TOKEN="your_token_here"

# Linux/Mac - for current session
export QASE_API_TOKEN=your_token_here

# Linux/Mac - permanent (add to ~/.bashrc or ~/.zshrc)
echo 'export QASE_API_TOKEN=your_token_here' >> ~/.bashrc
source ~/.bashrc
```

### **Step 2: Generate Template**
```bash
qase-test-creator.exe -create-template uatgt-suite1-tests.xlsx
```

**Output:**
```
✓ Template created: uatgt-suite1-tests.xlsx
Template created successfully!
You can now edit this file and use it with: -file uatgt-suite1-tests.xlsx
```

### **Step 3: Edit Excel File**

Open `uatgt-suite1-tests.xlsx` in Excel and add your test cases:

| title | description | suite_id | severity | priority | tags | step1_action | step1_expected | step2_action | step2_expected |
|-------|-------------|----------|----------|----------|------|--------------|----------------|--------------|----------------|
| User login | Test login flow | 1 | 1 | 1 | auth,login | Open login page | Page loads | Enter credentials | Success message |
| User logout | Test logout | 1 | 2 | 2 | auth,logout | Click logout | User logged out | - | - |
| Reset password | Password reset | 1 | 2 | 2 | auth,password | Click forgot password | Form shown | Enter email | Email sent |

**Important:** Make sure `suite_id` column = **1** for all rows

### **Step 4: Import to Qase**

With environment variable (recommended):
```bash
qase-test-creator.exe -project UATGT -file uatgt-suite1-tests.xlsx
```

With command line token:
```bash
qase-test-creator.exe -api-token YOUR_TOKEN -project UATGT -file uatgt-suite1-tests.xlsx
```

**Expected Output:**
```
Detected file type: .xlsx
Reading from sheet: TestCases
Found columns: [title description suite_id severity priority tags step1_action step1_expected step2_action step2_expected]
Successfully read 3 test case(s) from Excel file

Creating 3 test case(s) in project UATGT...
================================================
✓ Created test case: User login (ID: 101)
✓ Created test case: User logout (ID: 102)
✓ Created test case: Reset password (ID: 103)
================================================
Total: 3 | Success: 3 | Failed: 0
```

---

## 💡 **Quick Examples**

### **Example 1: Simple Test Case (Environment Variable)**
```bash
export QASE_API_TOKEN=abc123xyz
qase-test-creator.exe -project UATGT -suite 1 -title "Homepage loads correctly" -severity 3
```

### **Example 2: Simple Test Case (Command Line)**
```bash
qase-test-creator.exe -api-token abc123xyz -project UATGT -suite 1 -title "Homepage loads correctly" -severity 3
```

### **Example 3: Detailed Test Case (Environment Variable)**
```bash
export QASE_API_TOKEN=abc123xyz

qase-test-creator.exe ^
  -project UATGT ^
  -suite 1 ^
  -title "User can add item to cart" ^
  -description "Verify shopping cart functionality" ^
  -severity 1 ^
  -priority 1 ^
  -preconditions "User is logged in, product catalog is available" ^
  -postconditions "Item is added to cart, cart count is updated"
```

### **Example 4: PowerShell (Multi-line, Environment Variable)**
```powershell
$env:QASE_API_TOKEN="abc123xyz"

qase-test-creator.exe `
  -project UATGT `
  -suite 1 `
  -title "Payment processing" `
  -description "Verify payment gateway integration" `
  -severity 1 `
  -priority 1
```

### **Example 5: Linux/Mac (Multi-line, Environment Variable)**
```bash
export QASE_API_TOKEN=abc123xyz

./qase-test-creator \
  -project UATGT \
  -suite 1 \
  -title "API endpoint test" \
  -description "Verify REST API functionality" \
  -severity 2 \
  -priority 1
```

