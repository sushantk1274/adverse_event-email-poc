//go:build ignore
// +build ignore

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type EmailListResponse struct {
	Value []struct {
		ID              string    `json:"id"`
		Subject         string    `json:"subject"`
		From            EmailAddress `json:"from"`
		ReceivedDateTime time.Time `json:"receivedDateTime"`
		IsRead          bool      `json:"isRead"`
	} `json:"value"`
}

type EmailAddress struct {
	EmailAddress struct {
		Address string `json:"address"`
		Name    string `json:"name"`
	} `json:"emailAddress"`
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

	if clientID == "" || clientSecret == "" || tenantID == "" || mailbox == "" {
		log.Fatal("ERROR: Missing credentials in .env file")
	}

	log.Println("==============================================")
	log.Println("Listing Recent Emails")
	log.Println("==============================================")
	log.Printf("Mailbox: %s", mailbox)
	log.Println("==============================================")

	// Get access token
	log.Println("Getting access token...")
	token, err := getAccessToken(clientID, clientSecret, tenantID)
	if err != nil {
		log.Fatalf("✗ Failed to get token: %v", err)
	}
	log.Println("✓ Access token obtained")

	// List recent emails
	log.Println("\nFetching last 10 emails...")
	emails, err := listRecentEmails(token, mailbox)
	if err != nil {
		log.Fatalf("✗ Failed to list emails: %v", err)
	}

	log.Println("\n==============================================")
	log.Printf("Found %d recent emails:", len(emails.Value))
	log.Println("==============================================\n")

	for i, email := range emails.Value {
		log.Printf("%d. [%s] %s", i+1, email.ReceivedDateTime.Format("2006-01-02 15:04:05"), email.Subject)
		log.Printf("   From: %s <%s>", email.From.EmailAddress.Name, email.From.EmailAddress.Address)
		log.Printf("   Message ID: %s", email.ID)
		log.Printf("   Read: %v", email.IsRead)
		log.Println()
	}

	log.Println("==============================================")
}

func getAccessToken(clientID, clientSecret, tenantID string) (string, error) {
	tokenURL := fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/token", tenantID)

	data := fmt.Sprintf("client_id=%s&client_secret=%s&scope=https://graph.microsoft.com/.default&grant_type=client_credentials",
		clientID, clientSecret)

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("POST", tokenURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Body = http.NoBody

	resp, err := http.Post(tokenURL, "application/x-www-form-urlencoded", nil)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		var errorBody map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&errorBody)
		return "", fmt.Errorf("token request failed (status %d): %v", resp.StatusCode, errorBody)
	}

	var tokenResp TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", err
	}

	return tokenResp.AccessToken, nil
}

func listRecentEmails(token, mailbox string) (*EmailListResponse, error) {
	url := fmt.Sprintf("https://graph.microsoft.com/v1.0/users/%s/messages?$top=10&$orderby=receivedDateTime DESC", mailbox)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		var errorBody map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&errorBody)
		return nil, fmt.Errorf("list emails failed (status %d): %v", resp.StatusCode, errorBody)
	}

	var emails EmailListResponse
	if err := json.NewDecoder(resp.Body).Decode(&emails); err != nil {
		return nil, err
	}

	return &emails, nil
}
