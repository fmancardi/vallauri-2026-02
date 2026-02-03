import openpyxl

def create_test_cases():
    workbook = openpyxl.Workbook()
    sheet = workbook.active
    sheet.title = "Test Cases"

    headers = [
        "title",
        "description",
        "preconditions",
        "postconditions",
        "severity",
        "priority",
        "type",
        "behavior",
        "automation",
        "status",
        "suite_id",
        "milestone_id",
        "tags",
        "step1_action",
        "step1_expected"
    ]
    sheet.append(headers)

    # Helper function to create a test case row with default values
    def make_test_case(code_prefix, tc_number, description, action, expected):
        full_title = f"TC-{code_prefix}-{tc_number:03d} - {description}"
        return [
            full_title,
            description,
            "",  # preconditions
            "",  # postconditions
            1,   # severity
            1,   # priority
            1,   # type
            0,   # behavior
            0,   # automation
            "",  # status
            1,   # suite_id
            "",  # milestone_id
            "randomuserGUI", # tags
            action,
            expected
        ]

    test_cases_data = []
    tc_count = 0

    # --- Initial Load ---
    tc_count += 1
    test_cases_data.append(make_test_case(
        "IL", tc_count, "Verify initial page load displays a random user",
        "Navigate to the application URL.",
        "A single random user's information (name, email, etc.) is displayed on the screen. Default filter controls are visible."
    ))
    tc_count += 1
    test_cases_data.append(make_test_case(
        "IL", tc_count, "Verify default filter selections on load",
        "Observe the initial state of filter controls after page load.",
        "The 'all' gender option is selected, and a default set of nationalities (e.g., 5-6) are checked. The slider is at its default position (e.g., 1)."
    ))

    # --- Navigation ---
    tc_count += 1
    test_cases_data.append(make_test_case(
        "NAV", tc_count, "Navigate to the next user",
        "After initial load, click the 'Next' button.",
        "A different random user's information is displayed. The previous user is no longer visible."
    ))
    tc_count += 1
    test_cases_data.append(make_test_case(
        "NAV", tc_count, "Navigate back to the previous user",
        "Click 'Next', then click 'Previous'.",
        "The application displays the user that was shown before clicking 'Next'. If multiple users were loaded, the navigation should cycle through them."
    ))
    tc_count += 1
    test_cases_data.append(make_test_case(
        "NAV", tc_count, "Boundary check: navigate previous at first user",
        "Click 'Previous' when the first user in the loaded set is displayed.",
        "The 'Previous' button is disabled or wrapped around to the last user if configured. No error message is shown."
    ))
    tc_count += 1
    test_cases_data.append(make_test_case(
        "NAV", tc_count, "Boundary check: navigate next at last user",
        "Load multiple users using the slider. Click 'Next' until the last user is displayed, then click 'Next' again.",
        "The 'Next' button is disabled or wrapped around to the first user if configured. No error message is shown."
    ))

    # --- Number of Records Slider ---
    tc_count += 1
    test_cases_data.append(make_test_case(
        "SLD", tc_count, "Change number of users to load using slider",
        "Move the slider to a different value (e.g., from 1 to 5) and observe the display.",
        "The application reloads and now allows navigation through 5 distinct users. The displayed user changes."
    ))
    tc_count += 1
    test_cases_data.append(make_test_case(
        "SLD", tc_count, "Verify slider affects navigation range",
        "Set slider to 3, navigate 'Next' twice. Then set slider to 1. Try to navigate 'Next'.",
        "After setting slider to 1, navigation buttons (Next/Previous) become disabled or only show one user. Only one user is displayable."
    ))

    # --- Gender Filter ---
    tc_count += 1
    test_cases_data.append(make_test_case(
        "GEN", tc_count, "Filter by 'Male' gender",
        "Select the 'Male' radio button. Verify the displayed user.",
        "The displayed user's gender is male. Subsequent navigations also show only male users."
    ))
    tc_count += 1
    test_cases_data.append(make_test_case(
        "GEN", tc_count, "Filter by 'Female' gender",
        "Select the 'Female' radio button. Verify the displayed user.",
        "The displayed user's gender is female. Subsequent navigations also show only female users."
    ))
    tc_count += 1
    test_cases_data.append(make_test_case(
        "GEN", tc_count, "Filter by 'All' genders",
        "Select 'Male', then select 'All'.",
        "The displayed user can be either male or female. Subsequent navigations show users of mixed genders."
    ))

    # --- Nationality Filter ---
    tc_count += 1
    test_cases_data.append(make_test_case(
        "NAT", tc_count, "Filter by a single nationality",
        "Check one nationality checkbox (e.g., 'Brazil'). Verify the displayed user.",
        "The displayed user's nationality matches 'Brazil'. Subsequent navigations show only Brazilian users."
    ))
    tc_count += 1
    test_cases_data.append(make_test_case(
        "NAT", tc_count, "Filter by multiple nationalities",
        "Check two nationality checkboxes (e.g., 'Germany' and 'Italy'). Verify the displayed user.",
        "The displayed user's nationality is either German or Italian. Subsequent navigations show users from the selected nationalities."
    ))
    tc_count += 1
    test_cases_data.append(make_test_case(
        "NAT", tc_count, "Deselect all nationalities",
        "Uncheck all nationality checkboxes. Observe behavior.",
        "The application either shows an error/warning, or defaults to showing users of all nationalities, or keeps displaying the last loaded users (if no reload is triggered). (Need to clarify expected behavior for actual implementation)."
    ))

    # --- Combinations ---
    tc_count += 1
    test_cases_data.append(make_test_case(
        "COMB", tc_count, "Combine slider and gender filter",
        "Set slider to 10. Select 'Female'. Navigate through users.",
        "10 female users are loaded and navigable. All displayed users are female."
    ))
    tc_count += 1
    test_cases_data.append(make_test_case(
        "COMB", tc_count, "Combine gender and nationality filter",
        "Select 'Male'. Check 'Italy' nationality. Navigate through users.",
        "Only male Italian users are displayed and navigable."
    ))
    tc_count += 1
    test_cases_data.append(make_test_case(
        "COMB", tc_count, "Combine slider, gender, and nationality filter",
        "Set slider to 5. Select 'Female'. Check 'Brazil' nationality. Navigate through users.",
        "5 female Brazilian users are loaded and navigable. All displayed users are female and Brazilian."
    ))

    # --- Responsiveness (Manual Check) ---
    tc_count += 1
    test_cases_data.append(make_test_case(
        "RESP", tc_count, "Verify responsive layout on small screens",
        "Open the application in a browser and resize the window to simulate a mobile device or open on a mobile device.",
        "The layout of the user information and filter controls adjusts appropriately for smaller screen sizes, remaining usable and visually appealing."
    ))


    for row in test_cases_data:
        sheet.append(row)

    workbook.save("uat-random-user.xlsx")

if __name__ == "__main__":
    create_test_cases()