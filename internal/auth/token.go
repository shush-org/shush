package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/patchware-org/shush/internal/storage"
)

var tokenCacheKey = "token_cache"

// Token represents a standardized token structure
type Token struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	IDToken      string    `json:"id_token"`
	TokenType    string    `json:"token_type,omitempty"`
	ExpiresAt    time.Time `json:"expires_at"`
	IssuedAt     time.Time `json:"issued_at"`
}

// SaveToken saves the token to the file system
func SaveToken(tokenResp *TokenResponse) error {
	st, err := storage.NewStorage()

	now := time.Now()
	token := &Token{
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		IDToken:      tokenResp.IDToken,
		TokenType:    tokenResp.TokenType,
		ExpiresAt:    now.Add(time.Duration(tokenResp.ExpiresIn) * time.Second),
		IssuedAt:     now,
	}
	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to encode token: %w", err)
	}

	return st.Save(tokenCacheKey, data)
}

// LoadToken loads the cached token from the file system
func LoadToken() (*Token, error) {
	st, err := storage.NewStorage()
	if err != nil {
		return nil, err
	}

	data, err := st.Load(tokenCacheKey)
	if err != nil {
		return nil, fmt.Errorf("failed to load token cache: %w", err)
	}

	var token Token
	if err := json.Unmarshal(data, &token); err != nil {
		return nil, fmt.Errorf("failed to decode token: %w", err)
	}

	return &token, nil
}
// RemoveToken deletes the cached token using the storage abstraction
func RemoveToken() error {
	st, err := storage.NewStorage()
	if err != nil {
		return err
	}

	if err := st.Delete(tokenCacheKey); err != nil {
		return fmt.Errorf("failed to remove token cache: %w", err)
	}
	return nil
}

// IsTokenValid checks if the cached token exists and is not expired
func IsTokenValid() bool {
	token, err := LoadToken()
	if err != nil {
		return false
	}

	// Consider token invalid if it expires within 5 minutes
	return time.Now().Add(5 * time.Minute).Before(token.ExpiresAt)
}

// RefreshAccessToken refreshes the access token using the refresh token
func RefreshAccessToken(refreshToken, authServiceURL, clientID string) (*TokenResponse, error) {
	data := url.Values{}
	data.Set("grant_type", "refresh_token")
	data.Set("refresh_token", refreshToken)
	data.Set("client_id", clientID)

	resp, err := http.PostForm(authServiceURL+"/token", data)
	if err != nil {
		return nil, fmt.Errorf("failed to make refresh request: %w", err)
	}
	defer resp.Body.Close()

	var tokenResp TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, fmt.Errorf("failed to decode refresh response: %w", err)
	}

	if tokenResp.Error != "" {
		return nil, fmt.Errorf("refresh failed: %s - %s", tokenResp.Error, tokenResp.ErrorDesc)
	}

	return &tokenResp, nil
}

// GetValidToken returns a valid access token, refreshing if necessary
func GetValidToken(authServiceURL, clientID string) (string, error) {
	// Check if we have a valid token
	if IsTokenValid() {
		token, err := LoadToken()
		if err == nil {
			return token.AccessToken, nil
		}
	}

	// Try to load token and refresh if needed
	token, err := LoadToken()
	if err != nil {
		return "", fmt.Errorf("no valid token available, please run 'login' command")
	}

	// Try to refresh the token
	refreshed, err := RefreshAccessToken(token.RefreshToken, authServiceURL, clientID)
	if err != nil {
		return "", fmt.Errorf("token refresh failed, please run 'login' command: %w", err)
	}

	// Save the refreshed token
	if err := SaveToken(refreshed); err != nil {
		// Log warning but still return the token
		fmt.Printf("Warning: failed to save refreshed token: %v\n", err)
	}

	return refreshed.AccessToken, nil
}
