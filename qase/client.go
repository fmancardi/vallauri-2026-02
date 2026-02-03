package main

import (
	"net/http"
	"time"
)

const (
	baseURL = "https://api.qase.io/v1"
)

// QaseClient represents the API client
type QaseClient struct {
	token      string
	httpClient *http.Client
}

// NewQaseClient creates a new Qase API client
func NewQaseClient(token string) *QaseClient {
	return &QaseClient{
		token: token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// TestCase represents a test case to be created
type TestCase struct {
	Title          string     `json:"title"`
	Description    string     `json:"description,omitempty"`
	Preconditions  string     `json:"preconditions,omitempty"`
	Postconditions string     `json:"postconditions,omitempty"`
	Severity       int        `json:"severity,omitempty"`
	Priority       int        `json:"priority,omitempty"`
	Type           int        `json:"type,omitempty"`
	Behavior       int        `json:"behavior,omitempty"`
	Automation     int        `json:"automation,omitempty"`
	Status         string     `json:"status,omitempty"`
	SuiteID        int        `json:"suite_id,omitempty"`
	MilestoneID    int        `json:"milestone_id,omitempty"`
	Steps          []Step     `json:"steps,omitempty"`
	Tags           []string   `json:"tags,omitempty"`
	Attachments    []string   `json:"attachments,omitempty"`
	CustomFields   []CustomField `json:"custom_fields,omitempty"`
}

// Step represents a test step
type Step struct {
	Position       int    `json:"position"`
	Action         string `json:"action"`
	ExpectedResult string `json:"expected_result,omitempty"`
	Data           string `json:"data,omitempty"`
}

// CustomField represents a custom field
type CustomField struct {
	ID    int         `json:"id"`
	Value interface{} `json:"value"`
}

// CreateTestCaseResponse represents the API response
type CreateTestCaseResponse struct {
	Status bool              `json:"status"`
	Result TestCaseResult    `json:"result"`
}

// TestCaseResult represents the created test case result
type TestCaseResult struct {
	ID             int    `json:"id"`
	Title          string `json:"title"`
	Description    string `json:"description"`
	Preconditions  string `json:"preconditions"`
	Postconditions string `json:"postconditions"`
	Severity       int    `json:"severity"`
	Priority       int    `json:"priority"`
	Type           int    `json:"type"`
	Behavior       int    `json:"behavior"`
	Automation     string `json:"automation"`
	Status         string `json:"status"`
	SuiteID        int    `json:"suite_id"`
}

// ErrorResponse represents an API error response
type ErrorResponse struct {
	Status       bool   `json:"status"`
	ErrorMessage string `json:"errorMessage"`
	ErrorFields  map[string][]string `json:"errorFields,omitempty"`
}
