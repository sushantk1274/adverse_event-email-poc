package utils

import (
	"testing"
)

func TestExtractCaseIDFromSubject(t *testing.T) {
	tests := []struct {
		name     string
		subject  string
		expected *string
	}{
		{
			name:     "Case ID in brackets",
			subject:  "[CASE2025-0001] Product A - Adverse Event Report",
			expected: stringPtr("CASE2025-0001"),
		},
		{
			name:     "Case ID without brackets",
			subject:  "CASE2025-0001 Product A - Adverse Event Report",
			expected: stringPtr("CASE2025-0001"),
		},
		{
			name:     "Re: with Case ID",
			subject:  "Re: [CASE2025-0042] Patient Follow-up",
			expected: stringPtr("CASE2025-0042"),
		},
		{
			name:     "Multiple Re: with Case ID",
			subject:  "Re: Re: Re: CASE2024-9999 Urgent",
			expected: stringPtr("CASE2024-9999"),
		},
		{
			name:     "No Case ID",
			subject:  "General inquiry about product",
			expected: nil,
		},
		{
			name:     "Invalid format - wrong year length",
			subject:  "CASE25-0001 Invalid",
			expected: nil,
		},
		{
			name:     "Invalid format - wrong sequence length",
			subject:  "CASE2025-001 Invalid",
			expected: nil,
		},
		{
			name:     "Empty subject",
			subject:  "",
			expected: nil,
		},
		{
			name:     "Case ID at end",
			subject:  "Follow up for CASE2025-1234",
			expected: stringPtr("CASE2025-1234"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ExtractCaseIDFromSubject(tt.subject)

			if tt.expected == nil {
				if result != nil {
					t.Errorf("Expected nil, got %s", *result)
				}
			} else {
				if result == nil {
					t.Errorf("Expected %s, got nil", *tt.expected)
				} else if *result != *tt.expected {
					t.Errorf("Expected %s, got %s", *tt.expected, *result)
				}
			}
		})
	}
}

func TestNormalizeSubject(t *testing.T) {
	tests := []struct {
		name     string
		subject  string
		expected string
	}{
		{
			name:     "Simple Re:",
			subject:  "Re: Patient Report",
			expected: "patient report",
		},
		{
			name:     "Multiple Re:",
			subject:  "Re: Re: Re: Patient Report",
			expected: "patient report",
		},
		{
			name:     "Fwd:",
			subject:  "Fwd: Important Message",
			expected: "important message",
		},
		{
			name:     "Mixed case",
			subject:  "Patient URGENT Report",
			expected: "patient urgent report",
		},
		{
			name:     "Extra spaces",
			subject:  "Patient   Report   Here",
			expected: "patient report here",
		},
		{
			name:     "Leading/trailing spaces",
			subject:  "  Patient Report  ",
			expected: "patient report",
		},
		{
			name:     "Multiple prefixes",
			subject:  "Re: Fwd: FW: Patient Report",
			expected: "patient report",
		},
		{
			name:     "Multiple prefixes only",
			subject:  "Re: Re: Fwd: ",
			expected: "",
		},
		{
			name:     "Case ID preserved",
			subject:  "[CASE2025-0001] Product A",
			expected: "[case2025-0001] product a",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := NormalizeSubject(tt.subject)
			if result != tt.expected {
				t.Errorf("Expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestGenerateCaseID(t *testing.T) {
	// Test that case IDs are generated and unique
	caseID1 := GenerateCaseID()
	caseID2 := GenerateCaseID()

	if caseID1 == "" {
		t.Error("Generated case ID should not be empty")
	}

	if caseID2 == "" {
		t.Error("Generated case ID should not be empty")
	}

	if caseID1 == caseID2 {
		t.Error("Generated case IDs should be unique")
	}

	// Test format: CASE####-####
	if len(caseID1) != 13 {
		t.Errorf("Case ID should be 13 characters long, got %d", len(caseID1))
	}

	if caseID1[0:4] != "CASE" {
		t.Errorf("Case ID should start with CASE, got %s", caseID1[0:4])
	}

	if caseID1[8] != '-' {
		t.Error("Case ID should have hyphen at position 8")
	}
}

func TestGenerateMessageID(t *testing.T) {
	prefix := "OUT"
	messageID1 := GenerateMessageID(prefix)

	if messageID1 == "" {
		t.Error("Generated message ID should not be empty")
	}

	if len(messageID1) <= len(prefix) {
		t.Error("Message ID should have timestamp after prefix")
	}

	if messageID1[0:len(prefix)] != prefix {
		t.Errorf("Message ID should start with %s, got %s", prefix, messageID1[0:len(prefix)])
	}

	// Check format: prefix-timestamp
	hasHyphen := false
	for i := len(prefix); i < len(messageID1); i++ {
		if messageID1[i] == '-' {
			hasHyphen = true
			break
		}
	}
	if !hasHyphen {
		t.Error("Message ID should contain hyphen separating prefix and timestamp")
	}
}

func TestIsValidCaseIDFormat(t *testing.T) {
	tests := []struct {
		name     string
		caseID   string
		expected bool
	}{
		{
			name:     "Valid case ID",
			caseID:   "CASE2025-0001",
			expected: true,
		},
		{
			name:     "Valid case ID - different year",
			caseID:   "CASE2024-9999",
			expected: true,
		},
		{
			name:     "Invalid - too short",
			caseID:   "CASE2025-001",
			expected: false,
		},
		{
			name:     "Invalid - too long",
			caseID:   "CASE2025-00001",
			expected: false,
		},
		{
			name:     "Invalid - wrong prefix",
			caseID:   "CASX2025-0001",
			expected: false,
		},
		{
			name:     "Invalid - missing hyphen",
			caseID:   "CASE20250001",
			expected: false,
		},
		{
			name:     "Invalid - non-numeric year",
			caseID:   "CASE202A-0001",
			expected: false,
		},
		{
			name:     "Invalid - non-numeric sequence",
			caseID:   "CASE2025-000A",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidCaseIDFormat(tt.caseID)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v for case ID: %s", tt.expected, result, tt.caseID)
			}
		})
	}
}

// Helper function to create string pointer
func stringPtr(s string) *string {
	return &s
}
