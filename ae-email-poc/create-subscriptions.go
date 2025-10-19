//go:build ignore
// +build ignore

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Subscription struct {
	ChangeType         string `json:"changeType"`
	NotificationURL    string `json:"notificationUrl"`
	Resource           string `json:"resource"`
	ExpirationDateTime string `json:"expirationDateTime"`
	ClientState        string `json:"clientState"`
}

type SubscriptionResponse struct {
	ID                 string `json:"id"`
	Resource           string `json:"resource"`
	ChangeType         string `json:"changeType"`
	NotificationURL    string `json:"notificationUrl"`
	ExpirationDateTime string `json:"expirationDateTime"`
	ClientState        string `json:"clientState"`
	CreatorID          string `json:"creatorId"`
	ApplicationID      string `json:"applicationId"`
}

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: No .env file found")
	}

	clientID := os.Getenv("CLIENT_ID")
	clientSecret := os.Getenv("CLIENT_SECRET")
	tenantID := os.Getenv("TENANT_ID")
	mailbox := os.Getenv("MAILBOX")
	clientState := os.Getenv("CLIENT_STATE")

	if clientID == "" || clientSecret == "" || tenantID == "" {
		log.Fatal("ERROR: Missing credentials in .env file")
	}

	if mailbox == "" {
		log.Fatal("ERROR: MAILBOX not set in .env file")
	}

	if clientState == "" {
		log.Println("WARNING: CLIENT_STATE not set, using default")
		clientState = "default-client-state"
	}

	// Get webhook URL from command line
	if len(os.Args) < 2 {
		log.Println("==============================================")
		log.Println("ERROR: Missing webhook URL")
		log.Println("==============================================")
		log.Println("Usage:")
		log.Println("  go run create-subscription.go <WEBHOOK_URL>")
		log.Println("")
		log.Println("Example:")
		log.Println("  go run create-subscription.go https://abc123.ngrok-free.dev/webhooks/email")
		log.Println("")
		log.Println("Your ngrok URL should look like:")
		log.Println("  https://[random-name].ngrok-free.dev/webhooks/email")
		log.Println("==============================================")
		os.Exit(1)
	}

	webhookURL := os.Args[1]

	log.Println("==============================================")
	log.Println("Creating Graph API Webhook Subscription")
	log.Println("==============================================")
	log.Printf("Mailbox:        %s", mailbox)
	log.Printf("Webhook URL:    %s", webhookURL)
	log.Printf("Client State:   %s", clientState)
	log.Println("==============================================")

	// Get access token
	log.Println("Step 1: Getting access token...")
	token, err := getAccessToken(clientID, clientSecret, tenantID)
	if err != nil {
		log.Fatalf("✗ Failed to get token: %v", err)
	}
	log.Println("✓ Access token obtained")

	// Create subscription
	log.Println("")
	log.Println("Step 2: Creating subscription...")
	subscription := Subscription{
		ChangeType:         "created",
		NotificationURL:    webhookURL,
		Resource:           fmt.Sprintf("/users/%s/messages", mailbox),
		ExpirationDateTime: time.Now().Add(3 * 24 * time.Hour).Format(time.RFC3339), // 3 days (max allowed)
		ClientState:        clientState,
	}

	subResp, err := createSubscription(token, subscription)
	if err != nil {
		log.Println("✗ Failed to create subscription")
		log.Println("")
		log.Println("Common reasons for failure:")
		log.Println("  1. Webhook URL is not accessible (is ngrok running?)")
		log.Println("  2. Your app is not running (is 'go run main.go' running?)")
		log.Println("  3. Firewall blocking the connection")
		log.Println("")
		log.Fatalf("Error details: %v", err)
	}

	log.Println("✓ Subscription created successfully!")
	log.Println("")
	log.Println("==============================================")
	log.Println("✅ Webhook Subscription Active!")
	log.Println("==============================================")
	log.Printf("Subscription ID:   %s", subResp.ID)
	log.Printf("Resource:          %s", subResp.Resource)
	log.Printf("Notification URL:  %s", subResp.NotificationURL)
	log.Printf("Change Type:       %s", subResp.ChangeType)
	log.Printf("Expires:           %s", subResp.ExpirationDateTime)
	log.Println("==============================================")
	log.Println("")
	log.Println("⚠️  IMPORTANT: Save this Subscription ID!")
	log.Printf("   Subscription ID: %s", subResp.ID)
	log.Println("")
	log.Println("==============================================")
	log.Println("What happens now:")
	log.Println("  1. When emails arrive at", mailbox)
	log.Println("  2. Microsoft sends notification to:", webhookURL)
	log.Println("  3. Your app receives and processes the notification")
	log.Println("==============================================")
	log.Println("")
	log.Println("Next steps:")
	log.Println("  1. ✓ Subscription created")
	log.Println("  2. Keep ngrok running (don't close it!)")
	log.Println("  3. Keep your app running (don't close it!)")
	log.Println("  4. Send test email to", mailbox)
	log.Println("  5. Reply from Yahoo/Gmail")
	log.Println("  6. Watch your app logs - you should see:")
	log.Println("     📧 New email received! Message ID: ...")
	log.Println("==============================================")
	log.Println("")
	log.Println("To verify subscription is active, run:")
	log.Println("  go run list-subscriptions.go")
	log.Println("==============================================")
}

func getAccessToken(clientID, clientSecret, tenantID string) (string, error) {
	tokenURL := fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/token", tenantID)

	data := fmt.Sprintf("client_id=%s&client_secret=%s&scope=https://graph.microsoft.com/.default&grant_type=client_credentials",
		clientID, clientSecret)

	resp, err := http.Post(tokenURL, "application/x-www-form-urlencoded", bytes.NewBufferString(data))
	if err != nil {
		return "", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		var errorBody map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&errorBody)
		return "", fmt.Errorf("token request failed (status %d): %v", resp.StatusCode, errorBody)
	}

	var tokenResp TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", fmt.Errorf("failed to parse token response: %w", err)
	}

	return tokenResp.AccessToken, nil
}

func createSubscription(token string, sub Subscription) (*SubscriptionResponse, error) {
	url := "https://graph.microsoft.com/v1.0/subscriptions"

	jsonData, err := json.Marshal(sub)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal subscription: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 201 {
		var errorBody map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&errorBody)
		return nil, fmt.Errorf("subscription creation failed (status %d): %v", resp.StatusCode, errorBody)
	}

	var subResp SubscriptionResponse
	if err := json.NewDecoder(resp.Body).Decode(&subResp); err != nil {
		return nil, fmt.Errorf("failed to parse subscription response: %w", err)
	}

	return &subResp, nil
}
