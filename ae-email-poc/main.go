package main

import (
	"ae-email-poc/auth"
	"ae-email-poc/config"
	"ae-email-poc/email"
	"ae-email-poc/models"
	"ae-email-poc/webhook"
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: No .env file found, using system environment variables")
	}

	// Read configuration from environment
	clientID := os.Getenv("CLIENT_ID")
	clientSecret := os.Getenv("CLIENT_SECRET")
	tenantID := os.Getenv("TENANT_ID")
	mailbox := os.Getenv("MAILBOX")
	receiverEmail := os.Getenv("RECEIVER_EMAIL")
	clientState := os.Getenv("CLIENT_STATE")
	port := os.Getenv("PORT")
	mongoURI := os.Getenv("MONGO_URI")
	mongoDBName := os.Getenv("MONGO_DB_NAME")

	// Set default values
	if port == "" {
		port = "8080"
	}
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017"
	}
	if mongoDBName == "" {
		mongoDBName = "ae_email_poc"
	}

	// Validate required configuration
	if clientID == "" || clientSecret == "" || tenantID == "" {
		log.Fatal("ERROR: Missing Azure AD credentials (CLIENT_ID, CLIENT_SECRET, TENANT_ID)")
	}

	if mailbox == "" {
		log.Fatal("ERROR: MAILBOX environment variable is required")
	}

	if receiverEmail == "" {
		log.Fatal("ERROR: RECEIVER_EMAIL environment variable is required")
	}

	if clientState == "" {
		log.Println("WARNING: CLIENT_STATE not set, using default (not secure for production)")
		clientState = "default-client-state"
	}

	// Display configuration
	log.Println("==============================================")
	log.Println("AE Email POC - Configuration")
	log.Println("==============================================")
	log.Printf("FROM (Mailbox):     %s", mailbox)
	log.Printf("TO (Receiver):      %s", receiverEmail)
	log.Printf("Tenant ID:          %s", tenantID)
	log.Printf("Port:               %s", port)
	log.Printf("MongoDB URI:        %s", mongoURI)
	log.Printf("MongoDB Database:   %s", mongoDBName)
	log.Println("==============================================")

	// Initialize MongoDB
	log.Println("Connecting to MongoDB...")
	if err := config.ConnectMongoDB(mongoURI, mongoDBName); err != nil {
		log.Fatalf("✗ MongoDB connection failed: %v", err)
	}

	// Create database indices
	log.Println("Setting up database indices...")
	if err := config.CreateIndices(); err != nil {
		log.Printf("⚠️ Warning: Failed to create indices: %v", err)
		log.Println("Continuing anyway - indices can be created manually")
	}

	// Setup graceful shutdown for MongoDB
	setupGracefulShutdown()

	// Initialize authentication client
	authClient := auth.NewGraphAuthClient(clientID, clientSecret, tenantID)

	// Test authentication
	log.Println("Testing authentication with Microsoft Graph API...")
	token, err := authClient.GetAccessToken()
	if err != nil {
		log.Fatalf("✗ Authentication failed: %v", err)
	}
	log.Printf("✓ Authentication successful! Token: %s...", token[:min(20, len(token))])

	// Initialize email sender
	sender := email.NewEmailSender(authClient, mailbox)

	// Send test email on startup
	log.Println("==============================================")
	log.Printf("Sending test email to %s...", receiverEmail)
	err = sender.SendEmail(
		receiverEmail,
		"POC Test - AE Email System Startup",
		generateTestEmailBody(mailbox, receiverEmail),
	)

	if err != nil {
		log.Printf("✗ Failed to send test email: %v", err)
		log.Println("  Please check your Azure AD permissions and mailbox configuration")
	} else {
		log.Printf("✓ Test email sent successfully!")
		log.Printf("  Check Gmail inbox: %s", receiverEmail)
		log.Println("  You should receive an email from:", mailbox)
	}

	// Setup HTTP server with Gin
	log.Println("==============================================")
	log.Println("Setting up HTTP server...")

	router := gin.Default()

	// Initialize webhook handler
	webhookHandler := webhook.NewWebhookHandler(authClient, mailbox, clientState)

	// Webhook endpoint - receives notifications from Microsoft Graph
	router.POST("/webhooks/email", webhookHandler.HandleWebhook)

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":      "ok",
			"from":        mailbox,
			"to":          receiverEmail,
			"webhook":     "/webhooks/email",
			"api":         "/api/send-email",
			"description": "AE Email POC System",
		})
	})

	// API endpoint to send email on demand
	router.POST("/api/send-email", func(c *gin.Context) {
		type EmailRequest struct {
			Subject string `json:"subject" binding:"required"`
			Body    string `json:"body" binding:"required"`
		}

		var req EmailRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{
				"error":   "Invalid request",
				"details": err.Error(),
			})
			return
		}

		log.Printf("API request to send email - Subject: %s", req.Subject)

		// Send email to static receiver
		err := sender.SendEmail(
			receiverEmail,
			req.Subject,
			req.Body,
		)

		if err != nil {
			log.Printf("Failed to send email: %v", err)
			c.JSON(500, gin.H{
				"error":   "Failed to send email",
				"details": err.Error(),
			})
			return
		}

		log.Printf("✓ Email sent successfully via API")

		c.JSON(200, gin.H{
			"message": "Email sent successfully",
			"from":    mailbox,
			"to":      receiverEmail,
			"subject": req.Subject,
		})
	})

	// API endpoints for querying collections
	router.GET("/api/sent-emails", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		cursor, err := config.SentEmailsCollection.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{bson.E{Key: "timestamp", Value: -1}}))
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to query sent emails", "details": err.Error()})
			return
		}
		defer cursor.Close(ctx)

		var emails []models.SentEmail
		if err := cursor.All(ctx, &emails); err != nil {
			c.JSON(500, gin.H{"error": "Failed to decode sent emails", "details": err.Error()})
			return
		}

		c.JSON(200, gin.H{
			"count":  len(emails),
			"emails": emails,
		})
	})

	router.GET("/api/received-emails", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		cursor, err := config.ReceivedEmailsCollection.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{bson.E{Key: "timestamp", Value: -1}}))
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to query received emails", "details": err.Error()})
			return
		}
		defer cursor.Close(ctx)

		var emails []models.ReceivedEmail
		if err := cursor.All(ctx, &emails); err != nil {
			c.JSON(500, gin.H{"error": "Failed to decode received emails", "details": err.Error()})
			return
		}

		c.JSON(200, gin.H{
			"count":  len(emails),
			"emails": emails,
		})
	})

	router.GET("/api/adverse-events", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		cursor, err := config.AdverseEventsCollection.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{bson.E{Key: "timestamp", Value: -1}}))
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to query adverse events", "details": err.Error()})
			return
		}
		defer cursor.Close(ctx)

		var events []models.AdverseEvent
		if err := cursor.All(ctx, &events); err != nil {
			c.JSON(500, gin.H{"error": "Failed to decode adverse events", "details": err.Error()})
			return
		}

		c.JSON(200, gin.H{
			"count":  len(events),
			"events": events,
		})
	})

	// Query by case_id endpoints
	router.GET("/api/case/:case_id", func(c *gin.Context) {
		caseID := c.Param("case_id")

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		// Find sent email
		var sentEmail models.SentEmail
		sentErr := config.SentEmailsCollection.FindOne(ctx, bson.M{"case_id": caseID}).Decode(&sentEmail)

		// Find received emails
		receivedCursor, receivedErr := config.ReceivedEmailsCollection.Find(ctx, bson.M{"case_id": caseID})
		var receivedEmails []models.ReceivedEmail
		if receivedErr == nil {
			defer receivedCursor.Close(ctx)
			receivedCursor.All(ctx, &receivedEmails)
		}

		// Find adverse events (multiple per case_id)
		adverseEventsCursor, aeErr := config.AdverseEventsCollection.Find(ctx, bson.M{"case_id": caseID})
		var adverseEvents []models.AdverseEvent
		if aeErr == nil {
			defer adverseEventsCursor.Close(ctx)
			adverseEventsCursor.All(ctx, &adverseEvents)
		}

		// Build response
		response := gin.H{
			"case_id": caseID,
		}

		if sentErr == nil {
			response["sent_email"] = sentEmail
		}
		if len(receivedEmails) > 0 {
			response["received_emails"] = receivedEmails
			response["received_count"] = len(receivedEmails)
		}
		if len(adverseEvents) > 0 {
			response["adverse_events"] = adverseEvents
			response["adverse_events_count"] = len(adverseEvents)
		}

		if sentErr != nil && len(receivedEmails) == 0 && len(adverseEvents) == 0 {
			c.JSON(404, gin.H{"error": "Case not found", "case_id": caseID})
			return
		}

		c.JSON(200, response)
	})

	router.GET("/api/cases", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		// Aggregate all unique case_ids from sent_emails
		sentPipeline := bson.A{
			bson.M{"$group": bson.M{"_id": "$case_id"}},
			bson.M{"$sort": bson.M{"_id": 1}},
		}

		cursor, err := config.SentEmailsCollection.Aggregate(ctx, sentPipeline)
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to query cases", "details": err.Error()})
			return
		}
		defer cursor.Close(ctx)

		var cases []string
		for cursor.Next(ctx) {
			var result struct {
				ID string `bson:"_id"`
			}
			if err := cursor.Decode(&result); err == nil {
				cases = append(cases, result.ID)
			}
		}

		c.JSON(200, gin.H{
			"count": len(cases),
			"cases": cases,
		})
	})

	// Root endpoint - API documentation
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"service": "AE Email POC System",
			"version": "2.0",
			"endpoints": gin.H{
				"GET /health":                 "Health check",
				"POST /api/send-email":        "Send email (body: {subject, body})",
				"POST /webhooks/email":        "Webhook for Microsoft Graph notifications",
				"GET /api/sent-emails":        "List all sent emails",
				"GET /api/received-emails":    "List all received emails",
				"GET /api/adverse-events":     "List all adverse events",
				"GET /api/cases":              "List all case IDs",
				"GET /api/case/:case_id":      "Get all data for a specific case",
			},
			"configuration": gin.H{
				"from": mailbox,
				"to":   receiverEmail,
			},
			"features": []string{
				"Case-based email threading",
				"Automatic case_id extraction from subject",
				"Header-based thread matching (in-reply-to, references)",
				"Fuzzy subject matching fallback",
				"Adverse event classification",
				"MongoDB persistence with indices",
			},
		})
	})

	// Start server
	log.Println("==============================================")
	log.Println("HTTP Server Starting...")
	log.Println("==============================================")
	log.Printf("Server URL: http://localhost:%s", port)
	log.Println("Endpoints:")
	log.Printf("  GET  /              - API documentation")
	log.Printf("  GET  /health        - Health check")
	log.Printf("  POST /api/send-email - Send email to %s", receiverEmail)
	log.Printf("  POST /webhooks/email - Receive webhook notifications")
	log.Println("==============================================")
	log.Printf("✓ Server is ready! Listening on port %s", port)
	log.Println("==============================================")

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// generateTestEmailBody creates HTML email body for test email
func generateTestEmailBody(from, to string) string {
	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background-color: #4CAF50; color: white; padding: 20px; text-align: center; }
        .content { background-color: #f9f9f9; padding: 20px; border: 1px solid #ddd; }
        .info { background-color: #e3f2fd; padding: 10px; margin: 10px 0; border-left: 4px solid #2196F3; }
        .footer { text-align: center; padding: 20px; color: #777; font-size: 12px; }
        .success { color: #4CAF50; font-weight: bold; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>AE Email System - POC Test</h1>
        </div>
        <div class="content">
            <h2>✓ System Test Successful!</h2>
            <p>This is a test email from the Adverse Event (AE) Email System POC.</p>
            
            <div class="info">
                <p><strong>Email Configuration:</strong></p>
                <ul>
                    <li><strong>FROM:</strong> %s</li>
                    <li><strong>TO:</strong> %s</li>
                    <li><strong>Status:</strong> <span class="success">Working</span></li>
                </ul>
            </div>
            
            <h3>Next Steps:</h3>
            <ol>
                <li>If you receive this email, the <strong>sending functionality is working</strong> ✓</li>
                <li><strong>Reply to this email</strong> to test the webhook/receiving functionality</li>
                <li>Check your application logs to see the webhook notification</li>
            </ol>
            
            <p><em>This email was sent automatically on application startup.</em></p>
        </div>
        <div class="footer">
            <p>AE Email POC System | Microsoft Graph API Integration</p>
            <p>100mslabs.com</p>
        </div>
    </div>
</body>
</html>
`, from, to)
}

// setupGracefulShutdown handles MongoDB cleanup on shutdown
func setupGracefulShutdown() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("\n🛑 Shutting down gracefully...")
		if err := config.DisconnectMongoDB(); err != nil {
			log.Printf("⚠️ Error disconnecting MongoDB: %v\n", err)
		}
		os.Exit(0)
	}()
}

// min helper function
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
