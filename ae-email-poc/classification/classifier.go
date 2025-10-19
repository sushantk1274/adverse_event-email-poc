package classification

import (
	"fmt"
	"log"
	"strings"

	"ae-email-poc/database"
	"ae-email-poc/models"
)

// Keywords for classification (simple rule-based approach)
var (
	criticalKeywords = []string{
		"death", "fatal", "life-threatening", "hospitalization", "emergency",
		"seizure", "cardiac arrest", "anaphylaxis", "severe bleeding",
	}

	severeKeywords = []string{
		"severe", "serious", "intense", "persistent", "unbearable",
		"hospitalized", "unable to function", "critical condition",
		"continuous pain", "extreme", "aggravated",
	}

	moderateKeywords = []string{
		"moderate", "significant", "uncomfortable", "distressing",
		"nausea", "vomiting", "fever", "rash", "swelling",
		"dizziness", "shortness of breath", "chest pain",
	}

	mildKeywords = []string{
		"mild", "slight", "minor", "headache", "tiredness",
		"fatigue", "drowsiness", "dry mouth", "itching",
	}
)

// ClassifyEmail analyzes email content and determines adverse event category
func ClassifyEmail(emailBody, subject string) (category string, description string) {
	// Combine subject and body for analysis
	content := strings.ToLower(subject + " " + emailBody)

	// Count keyword matches for each category
	criticalCount := countKeywords(content, criticalKeywords)
	severeCount := countKeywords(content, severeKeywords)
	moderateCount := countKeywords(content, moderateKeywords)
	mildCount := countKeywords(content, mildKeywords)

	// Determine classification based on highest match
	maxCount := 0
	category = models.CategoryUnknown

	if criticalCount > maxCount {
		maxCount = criticalCount
		category = models.CategoryCritical
	}
	if severeCount > maxCount {
		maxCount = severeCount
		category = models.CategorySevere
	}
	if moderateCount > maxCount {
		maxCount = moderateCount
		category = models.CategoryModerate
	}
	if mildCount > maxCount {
		maxCount = mildCount
		category = models.CategoryMild
	}

	// Extract description (first 200 chars of email body)
	description = emailBody
	if len(description) > 200 {
		description = description[:200] + "..."
	}

	return category, description
}

// countKeywords counts how many keywords from the list appear in the content
func countKeywords(content string, keywords []string) int {
	count := 0
	for _, keyword := range keywords {
		if strings.Contains(content, keyword) {
			count++
		}
	}
	return count
}

// ProcessReceivedEmail classifies and stores adverse event from received email
// This should only be called after the received email has been assigned a case_id
func ProcessReceivedEmail(receivedEmail *models.ReceivedEmail) error {
	if receivedEmail.CaseID == nil || *receivedEmail.CaseID == "" {
		return fmt.Errorf("cannot process email without case_id: message_id=%s", receivedEmail.MessageID)
	}

	log.Printf("🔍 Classifying email: %s (case_id: %s)\n", receivedEmail.MessageID, *receivedEmail.CaseID)
	log.Printf("📧 Email body length: %d characters\n", len(receivedEmail.EmailBodyRaw))
	log.Printf("📧 Email subject: %s\n", receivedEmail.SubjectRaw)

	// Classify the email content
	category, description := ClassifyEmail(receivedEmail.EmailBodyRaw, receivedEmail.SubjectRaw)

	log.Printf("📊 Classification Result: Category=%s, Description length=%d\n", category, len(description))

	// Extract parsed fields from email body if available
	parsedFields := make(map[string]string)

	// Add email sender info
	parsedFields["sender_email"] = receivedEmail.SenderEmail
	parsedFields["subject"] = receivedEmail.SubjectRaw

	if receivedEmail.SubjectParsed != nil {
		if receivedEmail.SubjectParsed.PatientID != "" {
			parsedFields["patient_id"] = receivedEmail.SubjectParsed.PatientID
		}
		if receivedEmail.SubjectParsed.DrugID != "" {
			parsedFields["drug_id"] = receivedEmail.SubjectParsed.DrugID
		}
		if receivedEmail.SubjectParsed.DrugName != "" {
			parsedFields["drug_name"] = receivedEmail.SubjectParsed.DrugName
		}
	}
	if receivedEmail.EmailBodyParsed != nil {
		if receivedEmail.EmailBodyParsed.ReporterName != "" {
			parsedFields["reporter_name"] = receivedEmail.EmailBodyParsed.ReporterName
		}
		if receivedEmail.EmailBodyParsed.PatientFullName != "" {
			parsedFields["patient_full_name"] = receivedEmail.EmailBodyParsed.PatientFullName
		}
	}

	log.Printf("📋 Parsed fields count: %d\n", len(parsedFields))

	// Create new adverse event for this received email
	adverseEvent, err := database.CreateAdverseEvent(
		*receivedEmail.CaseID,
		receivedEmail.MessageID,
		description,
		category,
		parsedFields,
	)
	if err != nil {
		return fmt.Errorf("failed to create adverse event: %w", err)
	}

	log.Printf("✅ Adverse event saved: Category=%s, case_id=%s, AE ID=%s\n",
		adverseEvent.AdverseEventCategory, adverseEvent.CaseID, adverseEvent.AdverseEventID)
	log.Printf("📝 Description: %s\n", truncateForLog(adverseEvent.Description, 200))
	return nil
}

// truncateForLog truncates string for logging
func truncateForLog(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
