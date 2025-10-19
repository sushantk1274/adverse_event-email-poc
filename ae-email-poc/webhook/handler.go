package webhook

import (
	"ae-email-poc/auth"
	"ae-email-poc/classification"
	"ae-email-poc/database"
	"ae-email-poc/email"
	"ae-email-poc/models"
	"ae-email-poc/utils"
	"log"
	"net/http"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

type WebhookHandler struct {
	authClient     *auth.GraphAuthClient
	mailbox        string
	clientState    string
	receiver       *email.EmailReceiver
	processingLock sync.Mutex
	processing     map[string]bool
}

type WebhookNotification struct {
	Value []struct {
		SubscriptionID string `json:"subscriptionId"`
		ClientState    string `json:"clientState"`
		ChangeType     string `json:"changeType"`
		Resource       string `json:"resource"`
		ResourceData   struct {
			ID string `json:"id"`
		} `json:"resourceData"`
	} `json:"value"`
}

func NewWebhookHandler(authClient *auth.GraphAuthClient, mailbox, clientState string) *WebhookHandler {
	return &WebhookHandler{
		authClient:  authClient,
		mailbox:     mailbox,
		clientState: clientState,
		receiver:    email.NewEmailReceiver(authClient, mailbox),
		processing:  make(map[string]bool),
	}
}

func (w *WebhookHandler) HandleWebhook(c *gin.Context) {
	// Handle validation request
	if validationToken := c.Query("validationToken"); validationToken != "" {
		log.Println("✓ Webhook validation request received")
		c.String(http.StatusOK, validationToken)
		return
	}

	// Parse notification
	var notification WebhookNotification
	if err := c.ShouldBindJSON(&notification); err != nil {
		log.Printf("Failed to parse webhook notification: %v", err)
		c.Status(http.StatusBadRequest)
		return
	}

	// Process each notification
	for _, n := range notification.Value {
		// Verify client state
		if n.ClientState != w.clientState {
			log.Println("⚠️  Invalid client state - possible security issue")
			continue
		}

		messageID := n.ResourceData.ID
		log.Printf("📧 New email received! Message ID: %s", messageID)

		// Process asynchronously
		go w.processEmail(messageID)
	}

	c.Status(http.StatusAccepted)
}

func (w *WebhookHandler) processEmail(messageID string) {
	// Use lock to prevent duplicate processing of the same message
	w.processingLock.Lock()

	// Check if already processing this message
	if w.processing[messageID] {
		w.processingLock.Unlock()
		log.Printf("⏭️  Already processing this message, skipping: %s", messageID)
		return
	}

	// Check if this email was already processed in database
	exists, err := database.EmailExistsByMessageID(messageID)
	if err != nil {
		w.processingLock.Unlock()
		log.Printf("❌ Error checking email existence: %v", err)
		return
	}
	if exists {
		w.processingLock.Unlock()
		log.Printf("⏭️  Email already processed in database, skipping: %s", messageID)
		return
	}

	// Mark as processing
	w.processing[messageID] = true
	w.processingLock.Unlock()

	// Ensure we clean up the processing flag when done
	defer func() {
		w.processingLock.Lock()
		delete(w.processing, messageID)
		w.processingLock.Unlock()
	}()

	// Fetch email data for processing (skip the verbose print)
	emailData, err := w.receiver.FetchEmail(messageID)
	if err != nil {
		log.Printf("❌ Failed to fetch email: %v", err)
		return
	}

	log.Printf("📧 Email received from: %s, Subject: %s\n", emailData.FromEmail, emailData.Subject)
	log.Printf("📄 Email body preview: %s\n", truncateString(emailData.Body, 100))

	// Filter out self-sent emails (from our own mailbox)
	if emailData.FromEmail == w.mailbox {
		log.Printf("⏭️  Skipping self-sent email from: %s\n", emailData.FromEmail)
		return
	}

	// Perform thread matching to determine case_id
	caseID, threadMatched := w.matchEmailThread(emailData)

	// If no case_id found, auto-generate one for this new thread
	if caseID == nil {
		newCaseID := utils.GenerateCaseID()
		caseID = &newCaseID
		threadMatched = false // Mark as not matched (new case)
		log.Printf("⚠️  No match found - generated new case_id: %s\n", *caseID)
	}

	// Create received email model
	receivedEmail := w.buildReceivedEmailModel(emailData, caseID, threadMatched)

	// Save received email to MongoDB IMMEDIATELY to prevent duplicates
	savedEmail, err := database.SaveReceivedEmail(receivedEmail)
	if err != nil {
		log.Printf("❌ Failed to save received email: %v", err)
		return
	}

	log.Printf("✅ Received email saved to database: message_id=%s, case_id=%s, thread_matched=%v\n",
		savedEmail.MessageID, *savedEmail.CaseID, savedEmail.ThreadMatched)

	// ALWAYS process and classify the email to create adverse event
	log.Printf("🔍 Processing adverse event for case_id: %s\n", *caseID)
	if err := classification.ProcessReceivedEmail(savedEmail); err != nil {
		log.Printf("❌ Failed to process adverse event: %v", err)
		return
	}
	log.Printf("🎉 Email processing complete for case_id: %s\n", *caseID)
}

// truncateString truncates a string to maxLength
func truncateString(s string, maxLength int) string {
	if len(s) <= maxLength {
		return s
	}
	return s[:maxLength] + "..."
}

// matchEmailThread implements the thread matching algorithm to determine case_id
// Returns (case_id, threadMatched) where case_id can be nil if no match found
func (w *WebhookHandler) matchEmailThread(emailData *email.EmailData) (*string, bool) {
	log.Println("🔍 Starting thread matching algorithm...")

	// Step 1: Try to extract case_id from subject
	if caseID := utils.ExtractCaseIDFromSubject(emailData.Subject); caseID != nil {
		log.Printf("✓ Found case_id in subject: %s\n", *caseID)
		return caseID, true
	}
	log.Println("⚬ No case_id found in subject, checking headers...")

	// Step 2: Check in-reply-to header
	if emailData.InReplyTo != "" {
		log.Printf("⚬ Checking in-reply-to header: %s\n", emailData.InReplyTo)
		// Try to find sent email by internet message ID
		// Note: In-reply-to contains the internet message ID, not our internal message_id
		// We need to search for sent emails with matching internet message ID
		// For simplicity, we'll use our message_id based matching
		// In production, you'd store internet_message_id in sent_emails too

		// Try finding by conversationID or references
		if caseID := w.findCaseIDByReferences(emailData.References); caseID != nil {
			log.Printf("✓ Found case_id via references: %s\n", *caseID)
			return caseID, true
		}
	}

	// Step 3: Check references header
	if len(emailData.References) > 0 {
		log.Printf("⚬ Checking references: %v\n", emailData.References)
		if caseID := w.findCaseIDByReferences(emailData.References); caseID != nil {
			log.Printf("✓ Found case_id via references: %s\n", *caseID)
			return caseID, true
		}
	}
	log.Println("⚬ No matches in headers, attempting fuzzy subject matching...")

	// Step 4: Fuzzy subject matching
	normalizedSubject := utils.NormalizeSubject(emailData.Subject)
	log.Printf("⚬ Normalized subject: %s\n", normalizedSubject)

	// Search recent sent and received emails for similar subjects
	recentSentEmails, err := database.FindRecentSentEmails(50, 72) // Last 72 hours, up to 50 emails
	if err != nil {
		log.Printf("⚠️ Failed to fetch recent sent emails: %v\n", err)
	} else {
		for _, sentEmail := range recentSentEmails {
			// Build a comparable subject from sent email's Subject array
			// Convert array back to struct for easy access
			subjectStruct := models.ConvertArrayToSubject(sentEmail.Subject)
			sentSubjectText := w.buildSubjectText(subjectStruct)
			normalizedSent := utils.NormalizeSubject(sentSubjectText)

			if w.subjectsMatch(normalizedSubject, normalizedSent) {
				log.Printf("✓ Fuzzy match found with sent email case_id: %s\n", sentEmail.CaseID)
				return &sentEmail.CaseID, true
			}
		}
	}

	recentReceivedEmails, err := database.FindRecentReceivedEmails(50, 72)
	if err != nil {
		log.Printf("⚠️ Failed to fetch recent received emails: %v\n", err)
	} else {
		for _, receivedEmail := range recentReceivedEmails {
			if receivedEmail.CaseID == nil {
				continue
			}
			normalizedReceived := utils.NormalizeSubject(receivedEmail.SubjectRaw)

			if w.subjectsMatch(normalizedSubject, normalizedReceived) {
				log.Printf("✓ Fuzzy match found with received email case_id: %s\n", *receivedEmail.CaseID)
				return receivedEmail.CaseID, true
			}
		}
	}

	log.Println("⚠️  No matches found - email will require manual triage")
	return nil, false
}

// findCaseIDByReferences searches for case_id using email references
func (w *WebhookHandler) findCaseIDByReferences(references []string) *string {
	// In a full implementation, we'd search for sent emails with matching internet message IDs
	// For now, we'll use a simplified approach with conversationID
	// This is a placeholder - in production you'd store internet_message_id in sent_emails
	return nil
}

// buildSubjectText constructs a readable subject from SubjectField struct
func (w *WebhookHandler) buildSubjectText(subject models.SubjectField) string {
	parts := []string{}
	if subject.CaseID != "" {
		parts = append(parts, subject.CaseID)
	}
	if subject.DrugName != "" {
		parts = append(parts, subject.DrugName)
	}
	if subject.AdverseEventCategory != "" {
		parts = append(parts, subject.AdverseEventCategory)
	}
	return strings.Join(parts, " ")
}

// subjectsMatch determines if two normalized subjects are similar enough to be considered a match
func (w *WebhookHandler) subjectsMatch(subject1, subject2 string) bool {
	// Simple exact match after normalization
	// In production, you might use Levenshtein distance or other fuzzy matching
	return subject1 == subject2 && subject1 != ""
}

// buildReceivedEmailModel constructs a ReceivedEmail model from EmailData
func (w *WebhookHandler) buildReceivedEmailModel(emailData *email.EmailData, caseID *string, threadMatched bool) *models.ReceivedEmail {
	// Try to parse subject if it contains case_id
	var subjectParsed *models.SubjectField
	if caseID != nil {
		// If we have a case_id, try to extract other fields from subject
		// For now, we'll just store the case_id
		subjectParsed = &models.SubjectField{
			CaseID: *caseID,
		}
	}

	// Build headers
	var headers *models.EmailHeaders
	if emailData.InReplyTo != "" || len(emailData.References) > 0 {
		headers = &models.EmailHeaders{
			InReplyTo:  emailData.InReplyTo,
			References: emailData.References,
		}
	}

	return &models.ReceivedEmail{
		CaseID:          caseID,
		MessageID:       emailData.MessageID,
		SenderEmail:     emailData.FromEmail,
		ReceiverEmails:  emailData.ToEmails,
		SubjectRaw:      emailData.Subject,
		SubjectParsed:   subjectParsed,
		EmailBodyRaw:    emailData.Body,
		EmailBodyParsed: nil, // TODO: Implement body parsing in future
		Timestamp:       emailData.ReceivedTime,
		Headers:         headers,
		ThreadMatched:   threadMatched,
	}
}
