package utils

import (
	"fmt"
	"sync"
	"time"
)

var (
	caseIDCounter int
	caseIDMutex   sync.Mutex
)

// GenerateCaseID generates a unique case ID in the format CASE2025-0001
// Format: CASE{YEAR}-{SEQUENCE}
func GenerateCaseID() string {
	caseIDMutex.Lock()
	defer caseIDMutex.Unlock()

	year := time.Now().Year()
	caseIDCounter++

	return fmt.Sprintf("CASE%d-%04d", year, caseIDCounter)
}

// GenerateMessageID generates a unique message ID for email tracking
// Format: OUT-{timestamp}-{random}
func GenerateMessageID(prefix string) string {
	timestamp := time.Now().UnixNano()
	return fmt.Sprintf("%s-%d", prefix, timestamp)
}

// ExtractCaseIDFromSubject attempts to extract case ID from email subject
// Looks for patterns like [CASE2025-0001] or CASE2025-0001
func ExtractCaseIDFromSubject(subject string) *string {
	// Simple pattern matching for CASE####-#### format
	// Check all positions including the last possible position
	if len(subject) < 13 {
		return nil
	}

	for i := 0; i <= len(subject)-13; i++ {
		if i+4 <= len(subject) && subject[i:i+4] == "CASE" && i+13 <= len(subject) {
			potentialCaseID := subject[i : i+13]
			// Basic validation: CASE followed by 4 digits, hyphen, 4 digits
			if isValidCaseIDFormat(potentialCaseID) {
				return &potentialCaseID
			}
		}
	}

	return nil
}

// isValidCaseIDFormat validates the case ID format
func isValidCaseIDFormat(caseID string) bool {
	if len(caseID) != 13 {
		return false
	}
	if caseID[0:4] != "CASE" {
		return false
	}
	if caseID[8] != '-' {
		return false
	}
	// Check if year and sequence are numeric
	for i := 4; i < 8; i++ {
		if caseID[i] < '0' || caseID[i] > '9' {
			return false
		}
	}
	for i := 9; i < 13; i++ {
		if caseID[i] < '0' || caseID[i] > '9' {
			return false
		}
	}
	return true
}

// NormalizeSubject removes common email prefixes and normalizes subject for comparison
func NormalizeSubject(subject string) string {
	// Convert to lowercase first for case-insensitive prefix matching
	normalized := ""
	for _, ch := range subject {
		if ch >= 'A' && ch <= 'Z' {
			normalized += string(ch + 32) // Convert to lowercase
		} else {
			normalized += string(ch)
		}
	}

	// Remove common prefixes (case-insensitive)
	prefixes := []string{"re: ", "fwd: ", "fw: "}

	for {
		changed := false
		for _, prefix := range prefixes {
			if len(normalized) >= len(prefix) && normalized[0:len(prefix)] == prefix {
				normalized = normalized[len(prefix):]
				changed = true
				break
			}
		}
		if !changed {
			break
		}
	}

	// Normalize spaces - remove leading, trailing, and multiple consecutive spaces
	result := ""
	prevSpace := false
	for _, ch := range normalized {
		if ch == ' ' {
			if !prevSpace && len(result) > 0 {
				result += string(ch)
			}
			prevSpace = true
		} else {
			result += string(ch)
			prevSpace = false
		}
	}

	// Trim trailing spaces
	for len(result) > 0 && result[len(result)-1] == ' ' {
		result = result[0 : len(result)-1]
	}

	return result
}
