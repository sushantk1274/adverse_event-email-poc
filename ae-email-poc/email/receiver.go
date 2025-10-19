package email

import (
	"ae-email-poc/auth"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
)

// EmailReceiver handles fetching emails from Microsoft Graph API
type EmailReceiver struct {
	authClient *auth.GraphAuthClient
	client     *resty.Client
	mailbox    string
}

// NewEmailReceiver creates a new email receiver
func NewEmailReceiver(authClient *auth.GraphAuthClient, mailbox string) *EmailReceiver {
	return &EmailReceiver{
		authClient: authClient,
		client:     resty.New(),
		mailbox:    mailbox,
	}
}

// FetchAndPrintEmail retrieves an email and prints the complete JSON with body content
func (r *EmailReceiver) FetchAndPrintEmail(messageID string) error {
	token, err := r.authClient.GetAccessToken()
	if err != nil {
		return fmt.Errorf("failed to get access token: %w", err)
	}

	// Fetch email with body content using $select parameter
	url := fmt.Sprintf("https://graph.microsoft.com/v1.0/users/%s/messages/%s?$select=id,subject,from,toRecipients,ccRecipients,receivedDateTime,sentDateTime,hasAttachments,body,bodyPreview,conversationId", r.mailbox, messageID)

	resp, err := r.client.R().
		SetHeader("Authorization", "Bearer "+token).
		SetHeader("Content-Type", "application/json").
		Get(url)

	if err != nil {
		return fmt.Errorf("failed to fetch email: %w", err)
	}

	if resp.StatusCode() != 200 {
		return fmt.Errorf("fetch email failed (status %d): %s", resp.StatusCode(), resp.String())
	}

	// Parse the JSON to extract key fields
	var emailData map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &emailData); err != nil {
		log.Printf("Failed to parse email JSON: %v", err)
	}

	// Print formatted output
	log.Println("\n" + repeatString("=", 100))
	log.Println("📧 EMAIL RECEIVED - FULL DETAILS")
	log.Println(repeatString("=", 100))
	log.Printf("Message ID: %s", messageID)
	log.Println(repeatString("-", 100))

	// Print key fields in a readable format
	if subject, ok := emailData["subject"].(string); ok {
		log.Printf("Subject: %s", subject)
	}

	if from, ok := emailData["from"].(map[string]interface{}); ok {
		if emailAddr, ok := from["emailAddress"].(map[string]interface{}); ok {
			log.Printf("From: %s <%s>", emailAddr["name"], emailAddr["address"])
		}
	}

	if receivedDateTime, ok := emailData["receivedDateTime"].(string); ok {
		log.Printf("Received: %s", receivedDateTime)
	}

	// Print body content
	if body, ok := emailData["body"].(map[string]interface{}); ok {
		log.Println(repeatString("-", 100))
		log.Println("📝 EMAIL BODY:")
		log.Println(repeatString("-", 100))
		if contentType, ok := body["contentType"].(string); ok {
			log.Printf("Content Type: %s", contentType)
		}
		if content, ok := body["content"].(string); ok {
			log.Println("\n" + content)
		}
	}

	log.Println("\n" + repeatString("-", 100))
	log.Println("📄 COMPLETE JSON RESPONSE:")
	log.Println(repeatString("-", 100))

	// Pretty print complete JSON
	var prettyJSON bytes.Buffer
	if err := json.Indent(&prettyJSON, resp.Body(), "", "  "); err != nil {
		log.Printf("Failed to format JSON: %v", err)
		log.Println("RAW JSON:")
		log.Println(string(resp.Body()))
	} else {
		log.Println(prettyJSON.String())
	}

	log.Println(repeatString("=", 100) + "\n")

	return nil
}

// EmailData represents structured email data
type EmailData struct {
	MessageID         string
	Subject           string
	FromEmail         string
	ToEmails          []string
	Body              string
	BodyHTML          string
	ReceivedTime      time.Time
	InReplyTo         string
	References        []string
	ConversationID    string
	InternetMessageID string
}

// FetchEmail retrieves email and returns structured data including headers for threading
func (r *EmailReceiver) FetchEmail(messageID string) (*EmailData, error) {
	token, err := r.authClient.GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}

	// Fetch email with body content and headers needed for threading
	// Note: Microsoft Graph doesn't expose in-reply-to directly, but we can use conversationId
	// and internetMessageId for threading
	url := fmt.Sprintf("https://graph.microsoft.com/v1.0/users/%s/messages/%s?$select=id,subject,from,toRecipients,receivedDateTime,body,conversationId,internetMessageId", r.mailbox, messageID)

	resp, err := r.client.R().
		SetHeader("Authorization", "Bearer "+token).
		SetHeader("Content-Type", "application/json").
		Get(url)

	if err != nil {
		return nil, fmt.Errorf("failed to fetch email: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("fetch email failed (status %d): %s", resp.StatusCode(), resp.String())
	}

	// Parse JSON response
	var emailData map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &emailData); err != nil {
		return nil, fmt.Errorf("failed to parse email JSON: %w", err)
	}

	// Extract structured data
	result := &EmailData{
		MessageID: messageID,
	}

	if subject, ok := emailData["subject"].(string); ok {
		result.Subject = subject
	}

	if from, ok := emailData["from"].(map[string]interface{}); ok {
		if emailAddr, ok := from["emailAddress"].(map[string]interface{}); ok {
			if address, ok := emailAddr["address"].(string); ok {
				result.FromEmail = address
			}
		}
	}

	if toRecipients, ok := emailData["toRecipients"].([]interface{}); ok {
		for _, recipient := range toRecipients {
			if recMap, ok := recipient.(map[string]interface{}); ok {
				if emailAddr, ok := recMap["emailAddress"].(map[string]interface{}); ok {
					if address, ok := emailAddr["address"].(string); ok {
						result.ToEmails = append(result.ToEmails, address)
					}
				}
			}
		}
	}

	if body, ok := emailData["body"].(map[string]interface{}); ok {
		if content, ok := body["content"].(string); ok {
			result.BodyHTML = content
			// Strip HTML tags for plain text processing
			result.Body = stripHTMLTags(content)
		}
	}

	if receivedDateTime, ok := emailData["receivedDateTime"].(string); ok {
		if t, err := time.Parse(time.RFC3339, receivedDateTime); err == nil {
			result.ReceivedTime = t
		}
	}

	// Extract threading information
	if conversationID, ok := emailData["conversationId"].(string); ok {
		result.ConversationID = conversationID
	}

	if internetMessageID, ok := emailData["internetMessageId"].(string); ok {
		result.InternetMessageID = internetMessageID
	}

	// To get actual in-reply-to and references, we need to fetch internetMessageHeaders
	// This requires a separate API call
	headers, err := r.fetchEmailHeaders(messageID, token)
	if err != nil {
		log.Printf("⚠️ Failed to fetch email headers: %v\n", err)
		// Don't fail the entire operation, threading will use fallback methods
	} else {
		result.InReplyTo = headers.InReplyTo
		result.References = headers.References
	}

	return result, nil
}

// EmailHeaders represents threading-related headers
type EmailHeaders struct {
	InReplyTo  string
	References []string
}

// fetchEmailHeaders retrieves internetMessageHeaders for threading
func (r *EmailReceiver) fetchEmailHeaders(messageID, token string) (*EmailHeaders, error) {
	url := fmt.Sprintf("https://graph.microsoft.com/v1.0/users/%s/messages/%s?$select=internetMessageHeaders", r.mailbox, messageID)

	resp, err := r.client.R().
		SetHeader("Authorization", "Bearer "+token).
		SetHeader("Content-Type", "application/json").
		Get(url)

	if err != nil {
		return nil, fmt.Errorf("failed to fetch headers: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("fetch headers failed: %s", resp.String())
	}

	var data map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &data); err != nil {
		return nil, fmt.Errorf("failed to parse headers JSON: %w", err)
	}

	headers := &EmailHeaders{
		References: []string{},
	}

	if internetMessageHeaders, ok := data["internetMessageHeaders"].([]interface{}); ok {
		for _, header := range internetMessageHeaders {
			if headerMap, ok := header.(map[string]interface{}); ok {
				name, _ := headerMap["name"].(string)
				value, _ := headerMap["value"].(string)

				switch strings.ToLower(name) {
				case "in-reply-to":
					headers.InReplyTo = value
				case "references":
					// References header can contain multiple message IDs separated by spaces
					refs := strings.Fields(value)
					headers.References = append(headers.References, refs...)
				}
			}
		}
	}

	return headers, nil
}

// stripHTMLTags removes HTML tags from content for classification
func stripHTMLTags(content string) string {
	// Simple HTML tag removal
	result := content
	result = strings.ReplaceAll(result, "<br>", "\n")
	result = strings.ReplaceAll(result, "<br/>", "\n")
	result = strings.ReplaceAll(result, "<p>", "\n")
	result = strings.ReplaceAll(result, "</p>", "\n")

	// Remove remaining tags
	inTag := false
	cleaned := strings.Builder{}
	for _, char := range result {
		if char == '<' {
			inTag = true
		} else if char == '>' {
			inTag = false
		} else if !inTag {
			cleaned.WriteRune(char)
		}
	}

	return strings.TrimSpace(cleaned.String())
}

// Helper function to repeat string
func repeatString(s string, count int) string {
	result := ""
	for i := 0; i < count; i++ {
		result += s
	}
	return result
}
