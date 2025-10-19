package database

import (
	"context"
	"fmt"
	"time"

	"ae-email-poc/config"
	"ae-email-poc/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// SaveSentEmail stores a sent email in the database with structured subject and body
func SaveSentEmail(sentEmail *models.SentEmail) (*models.SentEmail, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	sentEmail.Timestamp = time.Now()

	result, err := config.SentEmailsCollection.InsertOne(ctx, sentEmail)
	if err != nil {
		return nil, fmt.Errorf("failed to save sent email: %w", err)
	}

	sentEmail.ID = result.InsertedID.(primitive.ObjectID)
	return sentEmail, nil
}

// SaveReceivedEmail stores a received email in the database
func SaveReceivedEmail(receivedEmail *models.ReceivedEmail) (*models.ReceivedEmail, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := config.ReceivedEmailsCollection.InsertOne(ctx, receivedEmail)
	if err != nil {
		return nil, fmt.Errorf("failed to save received email: %w", err)
	}

	receivedEmail.ID = result.InsertedID.(primitive.ObjectID)
	return receivedEmail, nil
}

// UpdateReceivedEmailCaseID updates the case_id for a received email
func UpdateReceivedEmailCaseID(messageID, caseID string, threadMatched bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{"message_id": messageID}
	update := bson.M{
		"$set": bson.M{
			"case_id":        caseID,
			"thread_matched": threadMatched,
		},
	}

	_, err := config.ReceivedEmailsCollection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update received email case_id: %w", err)
	}

	return nil
}

// CreateAdverseEvent creates a new adverse event document for each received email
// Each received email creates a separate adverse event, even if they share the same case_id
func CreateAdverseEvent(caseID, sourceMessageID, description, category string, parsedFields map[string]string) (*models.AdverseEvent, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Always create new adverse event - one per received email
	adverseEventID := fmt.Sprintf("AE-%d", time.Now().UnixNano())
	adverseEvent := &models.AdverseEvent{
		CaseID:               caseID,
		AdverseEventID:       adverseEventID,
		SourceMessageID:      sourceMessageID,
		Description:          description,
		AdverseEventCategory: category,
		ParsedFields:         parsedFields,
		Timestamp:            time.Now(),
	}

	result, err := config.AdverseEventsCollection.InsertOne(ctx, adverseEvent)
	if err != nil {
		return nil, fmt.Errorf("failed to save adverse event: %w", err)
	}

	adverseEvent.ID = result.InsertedID.(primitive.ObjectID)
	return adverseEvent, nil
}

// EmailExistsByMessageID checks if an email with given message ID already exists
func EmailExistsByMessageID(messageID string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	count, err := config.ReceivedEmailsCollection.CountDocuments(ctx, bson.M{"message_id": messageID})
	if err != nil {
		return false, fmt.Errorf("failed to check email existence: %w", err)
	}

	return count > 0, nil
}

// FindSentEmailByMessageID finds a sent email by its message ID
func FindSentEmailByMessageID(messageID string) (*models.SentEmail, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var sentEmail models.SentEmail
	err := config.SentEmailsCollection.FindOne(ctx, bson.M{"message_id": messageID}).Decode(&sentEmail)
	if err != nil {
		return nil, fmt.Errorf("failed to find sent email: %w", err)
	}

	return &sentEmail, nil
}

// FindSentEmailByCaseID finds a sent email by case_id
func FindSentEmailByCaseID(caseID string) (*models.SentEmail, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var sentEmail models.SentEmail
	err := config.SentEmailsCollection.FindOne(ctx, bson.M{"case_id": caseID}).Decode(&sentEmail)
	if err != nil {
		return nil, fmt.Errorf("failed to find sent email by case_id: %w", err)
	}

	return &sentEmail, nil
}

// FindReceivedEmailsByCaseID finds all received emails for a given case_id
func FindReceivedEmailsByCaseID(caseID string) ([]models.ReceivedEmail, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := config.ReceivedEmailsCollection.Find(ctx, bson.M{"case_id": caseID})
	if err != nil {
		return nil, fmt.Errorf("failed to find received emails: %w", err)
	}
	defer cursor.Close(ctx)

	var emails []models.ReceivedEmail
	if err := cursor.All(ctx, &emails); err != nil {
		return nil, fmt.Errorf("failed to decode received emails: %w", err)
	}

	return emails, nil
}

// FindAdverseEventsByCaseID finds all adverse events for a given case_id
// Returns multiple adverse events as each received email creates a separate adverse event
func FindAdverseEventsByCaseID(caseID string) ([]models.AdverseEvent, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := config.AdverseEventsCollection.Find(ctx, bson.M{"case_id": caseID})
	if err != nil {
		return nil, fmt.Errorf("failed to find adverse events: %w", err)
	}
	defer cursor.Close(ctx)

	var adverseEvents []models.AdverseEvent
	if err := cursor.All(ctx, &adverseEvents); err != nil {
		return nil, fmt.Errorf("failed to decode adverse events: %w", err)
	}

	return adverseEvents, nil
}

// FindRecentSentEmails finds recent sent emails with normalized subjects for fuzzy matching
func FindRecentSentEmails(limit int, hoursBack int) ([]models.SentEmail, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	timeThreshold := time.Now().Add(-time.Duration(hoursBack) * time.Hour)
	filter := bson.M{"timestamp": bson.M{"$gte": timeThreshold}}
	opts := options.Find().SetSort(bson.D{{Key: "timestamp", Value: -1}}).SetLimit(int64(limit))

	cursor, err := config.SentEmailsCollection.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to find recent sent emails: %w", err)
	}
	defer cursor.Close(ctx)

	var emails []models.SentEmail
	if err := cursor.All(ctx, &emails); err != nil {
		return nil, fmt.Errorf("failed to decode sent emails: %w", err)
	}

	return emails, nil
}

// FindRecentReceivedEmails finds recent received emails for fuzzy matching
func FindRecentReceivedEmails(limit int, hoursBack int) ([]models.ReceivedEmail, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	timeThreshold := time.Now().Add(-time.Duration(hoursBack) * time.Hour)
	filter := bson.M{"timestamp": bson.M{"$gte": timeThreshold}}
	opts := options.Find().SetSort(bson.D{{Key: "timestamp", Value: -1}}).SetLimit(int64(limit))

	cursor, err := config.ReceivedEmailsCollection.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to find recent received emails: %w", err)
	}
	defer cursor.Close(ctx)

	var emails []models.ReceivedEmail
	if err := cursor.All(ctx, &emails); err != nil {
		return nil, fmt.Errorf("failed to decode received emails: %w", err)
	}

	return emails, nil
}
