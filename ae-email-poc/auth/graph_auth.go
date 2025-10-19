package auth

import (
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	"github.com/go-resty/resty/v2"
)

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

type GraphAuthClient struct {
	ClientID     string
	ClientSecret string
	TenantID     string
	client       *resty.Client
	cachedToken  string
	tokenExpiry  time.Time
}

func NewGraphAuthClient(clientID, clientSecret, tenantID string) *GraphAuthClient {
	return &GraphAuthClient{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		TenantID:     tenantID,
		client:       resty.New(),
	}
}

func (g *GraphAuthClient) GetAccessToken() (string, error) {
	// Return cached token if still valid
	if g.cachedToken != "" && time.Now().Before(g.tokenExpiry) {
		return g.cachedToken, nil
	}

	// Request new token
	tokenURL := fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/token", g.TenantID)

	data := url.Values{}
	data.Set("client_id", g.ClientID)
	data.Set("client_secret", g.ClientSecret)
	data.Set("scope", "https://graph.microsoft.com/.default")
	data.Set("grant_type", "client_credentials")

	resp, err := g.client.R().
		SetHeader("Content-Type", "application/x-www-form-urlencoded").
		SetBody(data.Encode()).
		Post(tokenURL)

	if err != nil {
		return "", fmt.Errorf("failed to get token: %w", err)
	}

	if resp.StatusCode() != 200 {
		return "", fmt.Errorf("token request failed: %s", resp.String())
	}

	var tokenResp TokenResponse
	if err := json.Unmarshal(resp.Body(), &tokenResp); err != nil {
		return "", fmt.Errorf("failed to parse token response: %w", err)
	}

	// Cache token (refresh 5 minutes before expiry)
	g.cachedToken = tokenResp.AccessToken
	g.tokenExpiry = time.Now().Add(time.Duration(tokenResp.ExpiresIn-300) * time.Second)

	return tokenResp.AccessToken, nil
}
