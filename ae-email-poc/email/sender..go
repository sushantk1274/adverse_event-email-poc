package email

import (
	"ae-email-poc/auth"
	"ae-email-poc/database"
	"ae-email-poc/models"
	"ae-email-poc/utils"
	"fmt"
	"log"

	"github.com/go-resty/resty/v2"
)

type EmailSender struct {
	authClient *auth.GraphAuthClient
	client     *resty.Client
	mailbox    string
}

type SendEmailRequest struct {
	Message struct {
		Subject      string      `json:"subject"`
		Body         Body        `json:"body"`
		ToRecipients []Recipient `json:"toRecipients"`
	} `json:"message"`
	SaveToSentItems bool `json:"saveToSentItems"`
}

type Body struct {
	ContentType string `json:"contentType"`
	Content     string `json:"content"`
}

type Recipient struct {
	EmailAddress EmailAddress `json:"emailAddress"`
}

type EmailAddress struct {
	Address string `json:"address"`
}

func NewEmailSender(authClient *auth.GraphAuthClient, mailbox string) *EmailSender {
	return &EmailSender{
		authClient: authClient,
		client:     resty.New(),
		mailbox:    mailbox,
	}
}

// SendStructuredEmail sends an email with structured subject and body data
func (e *EmailSender) SendStructuredEmail(to string, subjectData models.SubjectField, bodyData models.EmailBodyField) (*models.SentEmail, error) {
	// Generate case_id if not provided
	if subjectData.CaseID == "" {
		subjectData.CaseID = utils.GenerateCaseID()
	}

	// Generate message ID
	messageID := utils.GenerateMessageID("OUT")

	// Format subject line to include case_id and product info
	subjectLine := fmt.Sprintf("[%s] %s - Adverse Event Report", subjectData.CaseID, subjectData.DrugName)

	// Format HTML email body with all structured fields
	htmlBody := formatStructuredEmailBody(subjectData, bodyData)

	// Send via Microsoft Graph API
	token, err := e.authClient.GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}

	req := SendEmailRequest{
		SaveToSentItems: true,
	}
	req.Message.Subject = subjectLine
	req.Message.Body = Body{
		ContentType: "HTML",
		Content:     htmlBody,
	}
	req.Message.ToRecipients = []Recipient{
		{EmailAddress: EmailAddress{Address: to}},
	}

	url := fmt.Sprintf("https://graph.microsoft.com/v1.0/users/%s/sendMail", e.mailbox)

	resp, err := e.client.R().
		SetHeader("Authorization", "Bearer "+token).
		SetHeader("Content-Type", "application/json").
		SetBody(req).
		Post(url)

	if err != nil {
		return nil, fmt.Errorf("failed to send email: %w", err)
	}

	if resp.StatusCode() != 202 {
		return nil, fmt.Errorf("send email failed: %s", resp.String())
	}

	// Save sent email to MongoDB with structured data
	// Convert structs to array format for storage
	sentEmail := &models.SentEmail{
		CaseID:         subjectData.CaseID,
		MessageID:      messageID,
		SenderEmail:    e.mailbox,
		ReceiverEmails: []string{to},
		Subject:        models.ConvertSubjectToArray(subjectData),
		EmailBody:      models.ConvertEmailBodyToArray(bodyData),
	}

	savedEmail, err := database.SaveSentEmail(sentEmail)
	if err != nil {
		log.Printf("⚠️ Failed to save sent email to database: %v\n", err)
		// Don't return error - email was sent successfully
		return sentEmail, nil
	}

	log.Printf("✅ Sent email saved to database: case_id=%s, message_id=%s\n", savedEmail.CaseID, savedEmail.MessageID)
	return savedEmail, nil
}

// SendEmail is a backward-compatible method for simple email sending
// It generates a case_id automatically
func (e *EmailSender) SendEmail(to, subject, body string) error {
	// Create minimal structured data
	subjectData := models.SubjectField{
		CaseID:   utils.GenerateCaseID(),
		DrugName: "General Report", // Default if not specified
	}

	bodyData := models.EmailBodyField{
		ReporterEmail: e.mailbox,
	}

	// Override with provided subject/body if needed
	// For backward compatibility, just send the simple email
	token, err := e.authClient.GetAccessToken()
	if err != nil {
		return fmt.Errorf("failed to get access token: %w", err)
	}

	messageID := utils.GenerateMessageID("OUT")

	req := SendEmailRequest{
		SaveToSentItems: true,
	}
	req.Message.Subject = subject
	req.Message.Body = Body{
		ContentType: "HTML",
		Content:     body,
	}
	req.Message.ToRecipients = []Recipient{
		{EmailAddress: EmailAddress{Address: to}},
	}

	url := fmt.Sprintf("https://graph.microsoft.com/v1.0/users/%s/sendMail", e.mailbox)

	resp, err := e.client.R().
		SetHeader("Authorization", "Bearer "+token).
		SetHeader("Content-Type", "application/json").
		SetBody(req).
		Post(url)

	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	if resp.StatusCode() != 202 {
		return fmt.Errorf("send email failed: %s", resp.String())
	}

	// Save sent email to MongoDB
	// Convert structs to array format for storage
	sentEmail := &models.SentEmail{
		CaseID:         subjectData.CaseID,
		MessageID:      messageID,
		SenderEmail:    e.mailbox,
		ReceiverEmails: []string{to},
		Subject:        models.ConvertSubjectToArray(subjectData),
		EmailBody:      models.ConvertEmailBodyToArray(bodyData),
	}

	_, err = database.SaveSentEmail(sentEmail)
	if err != nil {
		log.Printf("⚠️ Failed to save sent email to database: %v\n", err)
	}

	return nil
}

// formatStructuredEmailBody creates an HTML email body from structured fields
func formatStructuredEmailBody(subject models.SubjectField, body models.EmailBodyField) string {
	html := `
<!DOCTYPE html>
<html>
<head>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .section { margin: 20px 0; }
        .section-title { font-weight: bold; color: #2c5aa0; margin-bottom: 10px; }
        .field { margin: 5px 0; }
        .field-label { font-weight: bold; }
    </style>
</head>
<body>
    <h2>Adverse Event Report</h2>
    <div class="section">
        <div class="section-title">Case Information</div>
        <div class="field"><span class="field-label">Case ID:</span> %s</div>
        <div class="field"><span class="field-label">Patient ID:</span> %s</div>
        <div class="field"><span class="field-label">Drug ID:</span> %s</div>
        <div class="field"><span class="field-label">Product Name:</span> %s</div>
        <div class="field"><span class="field-label">AE Category:</span> %s</div>
    </div>

    <div class="section">
        <div class="section-title">Reporter Information</div>
        <div class="field"><span class="field-label">Name:</span> %s</div>
        <div class="field"><span class="field-label">Email:</span> %s</div>
        <div class="field"><span class="field-label">Role:</span> %s</div>
        <div class="field"><span class="field-label">Qualification:</span> %s</div>
        <div class="field"><span class="field-label">Address:</span> %s</div>
        <div class="field"><span class="field-label">Phone:</span> %s</div>
    </div>

    <div class="section">
        <div class="section-title">Patient Information</div>
        <div class="field"><span class="field-label">Full Name:</span> %s</div>
        <div class="field"><span class="field-label">Initials:</span> %s</div>
        <div class="field"><span class="field-label">Date of Birth:</span> %s</div>
        <div class="field"><span class="field-label">Gender:</span> %s</div>
        <div class="field"><span class="field-label">Manufacturer May Contact:</span> %s</div>
    </div>

    <div class="section">
        <div class="section-title">Product Information</div>
        <div class="field"><span class="field-label">Product Name:</span> %s</div>
        <div class="field"><span class="field-label">Strength & Form:</span> %s</div>
        <div class="field"><span class="field-label">Route of Administration:</span> %s</div>
        <div class="field"><span class="field-label">Program Name:</span> %s</div>
        <div class="field"><span class="field-label">Lot/Batch Number:</span> %s</div>
        <div class="field"><span class="field-label">Expiration Date:</span> %s</div>
    </div>
</body>
</html>
`

	return fmt.Sprintf(html,
		// Case Information
		subject.CaseID, subject.PatientID, subject.DrugID, subject.DrugName, subject.AdverseEventCategory,
		// Reporter Information
		body.ReporterName, body.ReporterEmail, body.ReporterRole, body.ReporterQualification, body.ReporterAddress, body.ReporterPhone,
		// Patient Information
		body.PatientFullName, body.PatientInitials, body.PatientDOB, body.PatientGender, body.ManufacturerMayContact,
		// Product Information
		body.ProductName, body.ProductStrengthAndForm, body.RouteOfAdministration, body.ProgramName, body.LotBatchNumber, body.ExpirationDate,
	)
}
