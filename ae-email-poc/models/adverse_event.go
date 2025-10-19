package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// AdverseEvent represents a classified adverse event from a received email
type AdverseEvent struct {
	ID                     primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	CaseID                 string             `bson:"case_id" json:"case_id"` // Primary linking field
	AdverseEventID         string             `bson:"adverse_event_id,omitempty" json:"adverse_event_id,omitempty"` // Optional internal AE ID
	SourceMessageID        string             `bson:"source_message_id" json:"source_message_id"` // The received message that produced this AE
	Description            string             `bson:"description" json:"description"`
	AdverseEventCategory   string             `bson:"adverse_event_category" json:"adverse_event_category"`
	ParsedFields           map[string]string  `bson:"parsed_fields,omitempty" json:"parsed_fields,omitempty"` // Structured fields parsed from email
	Timestamp              time.Time          `bson:"timestamp" json:"timestamp"`
}

// Adverse event categories
const (
	CategoryMild     = "Mild"
	CategoryModerate = "Moderate"
	CategorySevere   = "Severe"
	CategoryCritical = "Critical"
	CategoryUnknown  = "Unknown"
)
