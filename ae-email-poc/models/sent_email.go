package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// SubjectField represents a key-value pair in the email subject
type SubjectField struct {
	CaseID                 string `bson:"case_id,omitempty" json:"case_id,omitempty"`
	PatientID              string `bson:"patient_id,omitempty" json:"patient_id,omitempty"`
	DrugID                 string `bson:"drug_id,omitempty" json:"drug_id,omitempty"`
	DrugName               string `bson:"drug_name,omitempty" json:"drug_name,omitempty"`
	AdverseEventCategory   string `bson:"adverse_event_category,omitempty" json:"adverse_event_category,omitempty"`
}

// EmailBodyField represents a key-value pair in the email body
type EmailBodyField struct {
	ReporterName            string `bson:"reporter_name,omitempty" json:"reporter_name,omitempty"`
	ReporterEmail           string `bson:"reporter_email,omitempty" json:"reporter_email,omitempty"`
	ReporterRole            string `bson:"reporter_role,omitempty" json:"reporter_role,omitempty"`
	ReporterQualification   string `bson:"reporter_qualification,omitempty" json:"reporter_qualification,omitempty"`
	ReporterAddress         string `bson:"reporter_address,omitempty" json:"reporter_address,omitempty"`
	ReporterPhone           string `bson:"reporter_phone,omitempty" json:"reporter_phone,omitempty"`
	PatientFullName         string `bson:"patient_full_name,omitempty" json:"patient_full_name,omitempty"`
	PatientInitials         string `bson:"patient_initials,omitempty" json:"patient_initials,omitempty"`
	PatientDOB              string `bson:"patient_dob,omitempty" json:"patient_dob,omitempty"`
	PatientGender           string `bson:"patient_gender,omitempty" json:"patient_gender,omitempty"`
	ManufacturerMayContact  string `bson:"manufacturer_may_contact,omitempty" json:"manufacturer_may_contact,omitempty"`
	ProductName             string `bson:"product_name,omitempty" json:"product_name,omitempty"`
	ProductStrengthAndForm  string `bson:"product_strength_and_form,omitempty" json:"product_strength_and_form,omitempty"`
	RouteOfAdministration   string `bson:"route_of_administration,omitempty" json:"route_of_administration,omitempty"`
	ProgramName             string `bson:"program_name,omitempty" json:"program_name,omitempty"`
	LotBatchNumber          string `bson:"lot_batch_number,omitempty" json:"lot_batch_number,omitempty"`
	ExpirationDate          string `bson:"expiration_date,omitempty" json:"expiration_date,omitempty"`
}

// ThreadMetadata contains threading information
type ThreadMetadata struct {
	ThreadID string `bson:"thread_id,omitempty" json:"thread_id,omitempty"`
}

// SentEmail represents an outgoing email document in MongoDB
type SentEmail struct {
	ID               primitive.ObjectID   `bson:"_id,omitempty" json:"id,omitempty"`
	CaseID           string               `bson:"case_id" json:"case_id"`
	MessageID        string               `bson:"message_id" json:"message_id"` // Unique mail server message ID
	SenderEmail      string               `bson:"sender_email" json:"sender_email"`
	ReceiverEmails   []string             `bson:"receiver_emails" json:"receiver_emails"`
	Subject          []map[string]string  `bson:"subject" json:"subject"`           // Array of single-key objects
	EmailBody        []map[string]string  `bson:"email_body" json:"email_body"`     // Array of single-key objects
	Timestamp        time.Time            `bson:"timestamp" json:"timestamp"`
	Headers          map[string]string    `bson:"headers,omitempty" json:"headers,omitempty"` // Optional raw headers
	ThreadMetadata   *ThreadMetadata      `bson:"thread_metadata,omitempty" json:"thread_metadata,omitempty"`
}

// ConvertSubjectToArray converts SubjectField struct to array of single-key objects
func ConvertSubjectToArray(subject SubjectField) []map[string]string {
	result := []map[string]string{}

	if subject.CaseID != "" {
		result = append(result, map[string]string{"case_id": subject.CaseID})
	}
	if subject.PatientID != "" {
		result = append(result, map[string]string{"patient_id": subject.PatientID})
	}
	if subject.DrugID != "" {
		result = append(result, map[string]string{"drug_id": subject.DrugID})
	}
	if subject.DrugName != "" {
		result = append(result, map[string]string{"drug_name": subject.DrugName})
	}
	if subject.AdverseEventCategory != "" {
		result = append(result, map[string]string{"adverse_event_category": subject.AdverseEventCategory})
	}

	return result
}

// ConvertEmailBodyToArray converts EmailBodyField struct to array of single-key objects
func ConvertEmailBodyToArray(body EmailBodyField) []map[string]string {
	result := []map[string]string{}

	if body.ReporterName != "" {
		result = append(result, map[string]string{"reporter_name": body.ReporterName})
	}
	if body.ReporterEmail != "" {
		result = append(result, map[string]string{"reporter_email": body.ReporterEmail})
	}
	if body.ReporterRole != "" {
		result = append(result, map[string]string{"reporter_role": body.ReporterRole})
	}
	if body.ReporterQualification != "" {
		result = append(result, map[string]string{"reporter_qualification": body.ReporterQualification})
	}
	if body.ReporterAddress != "" {
		result = append(result, map[string]string{"reporter_address": body.ReporterAddress})
	}
	if body.ReporterPhone != "" {
		result = append(result, map[string]string{"reporter_phone": body.ReporterPhone})
	}
	if body.PatientFullName != "" {
		result = append(result, map[string]string{"patient_full_name": body.PatientFullName})
	}
	if body.PatientInitials != "" {
		result = append(result, map[string]string{"patient_initials": body.PatientInitials})
	}
	if body.PatientDOB != "" {
		result = append(result, map[string]string{"patient_dob": body.PatientDOB})
	}
	if body.PatientGender != "" {
		result = append(result, map[string]string{"patient_gender": body.PatientGender})
	}
	if body.ManufacturerMayContact != "" {
		result = append(result, map[string]string{"manufacturer_may_contact": body.ManufacturerMayContact})
	}
	if body.ProductName != "" {
		result = append(result, map[string]string{"product_name": body.ProductName})
	}
	if body.ProductStrengthAndForm != "" {
		result = append(result, map[string]string{"product_strength_and_form": body.ProductStrengthAndForm})
	}
	if body.RouteOfAdministration != "" {
		result = append(result, map[string]string{"route_of_administration": body.RouteOfAdministration})
	}
	if body.ProgramName != "" {
		result = append(result, map[string]string{"program_name": body.ProgramName})
	}
	if body.LotBatchNumber != "" {
		result = append(result, map[string]string{"lot_batch_number": body.LotBatchNumber})
	}
	if body.ExpirationDate != "" {
		result = append(result, map[string]string{"expiration_date": body.ExpirationDate})
	}

	return result
}

// ConvertArrayToSubject converts array of single-key objects back to SubjectField struct
func ConvertArrayToSubject(subjectArray []map[string]string) SubjectField {
	subject := SubjectField{}

	for _, item := range subjectArray {
		for key, value := range item {
			switch key {
			case "case_id":
				subject.CaseID = value
			case "patient_id":
				subject.PatientID = value
			case "drug_id":
				subject.DrugID = value
			case "drug_name":
				subject.DrugName = value
			case "adverse_event_category":
				subject.AdverseEventCategory = value
			}
		}
	}

	return subject
}

// ConvertArrayToEmailBody converts array of single-key objects back to EmailBodyField struct
func ConvertArrayToEmailBody(bodyArray []map[string]string) EmailBodyField {
	body := EmailBodyField{}

	for _, item := range bodyArray {
		for key, value := range item {
			switch key {
			case "reporter_name":
				body.ReporterName = value
			case "reporter_email":
				body.ReporterEmail = value
			case "reporter_role":
				body.ReporterRole = value
			case "reporter_qualification":
				body.ReporterQualification = value
			case "reporter_address":
				body.ReporterAddress = value
			case "reporter_phone":
				body.ReporterPhone = value
			case "patient_full_name":
				body.PatientFullName = value
			case "patient_initials":
				body.PatientInitials = value
			case "patient_dob":
				body.PatientDOB = value
			case "patient_gender":
				body.PatientGender = value
			case "manufacturer_may_contact":
				body.ManufacturerMayContact = value
			case "product_name":
				body.ProductName = value
			case "product_strength_and_form":
				body.ProductStrengthAndForm = value
			case "route_of_administration":
				body.RouteOfAdministration = value
			case "program_name":
				body.ProgramName = value
			case "lot_batch_number":
				body.LotBatchNumber = value
			case "expiration_date":
				body.ExpirationDate = value
			}
		}
	}

	return body
}
