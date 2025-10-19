package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// EmailHeaders contains threading-related email headers
type EmailHeaders struct {
	InReplyTo  string   `bson:"in_reply_to,omitempty" json:"in_reply_to,omitempty"`
	References []string `bson:"references,omitempty" json:"references,omitempty"`
}

// ReceivedEmail represents an incoming email document in MongoDB
type ReceivedEmail struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	CaseID          *string            `bson:"case_id,omitempty" json:"case_id,omitempty"` // Nullable until matched
	MessageID       string             `bson:"message_id" json:"message_id"` // Microsoft Graph message ID
	SenderEmail     string             `bson:"sender_email" json:"sender_email"`
	ReceiverEmails  []string           `bson:"receiver_emails" json:"receiver_emails"`
	SubjectRaw      string             `bson:"subject_raw" json:"subject_raw"`
	SubjectParsed   *SubjectField      `bson:"subject_parsed,omitempty" json:"subject_parsed,omitempty"`
	EmailBodyRaw    string             `bson:"email_body_raw" json:"email_body_raw"`
	EmailBodyParsed *EmailBodyField    `bson:"email_body_parsed,omitempty" json:"email_body_parsed,omitempty"`
	Timestamp       time.Time          `bson:"timestamp" json:"timestamp"`
	Headers         *EmailHeaders      `bson:"headers,omitempty" json:"headers,omitempty"`
	ThreadMatched   bool               `bson:"thread_matched" json:"thread_matched"`
}
