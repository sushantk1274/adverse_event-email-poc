package config

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// CreateIndices creates all necessary indices for the collections
func CreateIndices() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	log.Println("📊 Creating database indices...")

	// Indices for sent_emails collection
	if err := createSentEmailsIndices(ctx); err != nil {
		return err
	}

	// Indices for received_emails collection
	if err := createReceivedEmailsIndices(ctx); err != nil {
		return err
	}

	// Indices for adverse_events collection
	if err := createAdverseEventsIndices(ctx); err != nil {
		return err
	}

	log.Println("✅ All database indices created successfully")
	return nil
}

func createSentEmailsIndices(ctx context.Context) error {
	log.Println("  Creating indices for sent_emails collection...")

	// Index on case_id (non-unique, as we may send multiple emails per case)
	caseIDIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "case_id", Value: 1}},
		Options: options.Index().
			SetName("idx_case_id").
			SetBackground(true),
	}

	// Unique index on message_id
	messageIDIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "message_id", Value: 1}},
		Options: options.Index().
			SetName("idx_message_id").
			SetUnique(true).
			SetBackground(true),
	}

	// Index on timestamp for sorting
	timestampIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "timestamp", Value: -1}},
		Options: options.Index().
			SetName("idx_timestamp").
			SetBackground(true),
	}

	_, err := SentEmailsCollection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		caseIDIndex,
		messageIDIndex,
		timestampIndex,
	})

	if err != nil {
		return err
	}

	log.Println("  ✓ sent_emails indices created")
	return nil
}

func createReceivedEmailsIndices(ctx context.Context) error {
	log.Println("  Creating indices for received_emails collection...")

	// Index on case_id (nullable, used for querying emails by case)
	caseIDIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "case_id", Value: 1}},
		Options: options.Index().
			SetName("idx_case_id").
			SetBackground(true).
			SetSparse(true), // Sparse index for nullable field
	}

	// Unique index on message_id
	messageIDIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "message_id", Value: 1}},
		Options: options.Index().
			SetName("idx_message_id").
			SetUnique(true).
			SetBackground(true),
	}

	// Index on timestamp for sorting and recent email queries
	timestampIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "timestamp", Value: -1}},
		Options: options.Index().
			SetName("idx_timestamp").
			SetBackground(true),
	}

	// Index on headers.in_reply_to for thread matching
	inReplyToIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "headers.in_reply_to", Value: 1}},
		Options: options.Index().
			SetName("idx_in_reply_to").
			SetBackground(true).
			SetSparse(true),
	}

	// Index on thread_matched for finding unmatched emails
	threadMatchedIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "thread_matched", Value: 1}},
		Options: options.Index().
			SetName("idx_thread_matched").
			SetBackground(true),
	}

	_, err := ReceivedEmailsCollection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		caseIDIndex,
		messageIDIndex,
		timestampIndex,
		inReplyToIndex,
		threadMatchedIndex,
	})

	if err != nil {
		return err
	}

	log.Println("  ✓ received_emails indices created")
	return nil
}

func createAdverseEventsIndices(ctx context.Context) error {
	log.Println("  Creating indices for adverse_events collection...")

	// Index on case_id (non-unique, multiple adverse events per case)
	caseIDIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "case_id", Value: 1}},
		Options: options.Index().
			SetName("idx_case_id").
			SetBackground(true),
	}

	// Index on adverse_event_category for filtering
	categoryIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "adverse_event_category", Value: 1}},
		Options: options.Index().
			SetName("idx_category").
			SetBackground(true),
	}

	// Index on timestamp for sorting
	timestampIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "timestamp", Value: -1}},
		Options: options.Index().
			SetName("idx_timestamp").
			SetBackground(true),
	}

	// Index on source_message_id for reverse lookup
	sourceIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "source_message_id", Value: 1}},
		Options: options.Index().
			SetName("idx_source_message_id").
			SetBackground(true),
	}

	_, err := AdverseEventsCollection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		caseIDIndex,
		categoryIndex,
		timestampIndex,
		sourceIndex,
	})

	if err != nil {
		return err
	}

	log.Println("  ✓ adverse_events indices created")
	return nil
}
