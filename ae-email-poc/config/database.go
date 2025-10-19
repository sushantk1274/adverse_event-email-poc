package config

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	MongoClient *mongo.Client
	MongoDB     *mongo.Database
)

// Collections
var (
	SentEmailsCollection     *mongo.Collection
	ReceivedEmailsCollection *mongo.Collection
	AdverseEventsCollection  *mongo.Collection
)

// ConnectMongoDB initializes the MongoDB connection
func ConnectMongoDB(mongoURI, dbName string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Create MongoDB client
	clientOptions := options.Client().ApplyURI(mongoURI)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Ping to verify connection
	if err := client.Ping(ctx, nil); err != nil {
		return fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	log.Println("✅ Connected to MongoDB successfully")

	// Set global variables
	MongoClient = client
	MongoDB = client.Database(dbName)

	// Initialize collections
	SentEmailsCollection = MongoDB.Collection("sent_emails")
	ReceivedEmailsCollection = MongoDB.Collection("received_emails")
	AdverseEventsCollection = MongoDB.Collection("adverse_events")

	log.Printf("✅ Initialized collections: sent_emails, received_emails, adverse_events\n")

	return nil
}

// DisconnectMongoDB closes the MongoDB connection
func DisconnectMongoDB() error {
	if MongoClient == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := MongoClient.Disconnect(ctx); err != nil {
		return fmt.Errorf("failed to disconnect from MongoDB: %w", err)
	}

	log.Println("✅ Disconnected from MongoDB")
	return nil
}
