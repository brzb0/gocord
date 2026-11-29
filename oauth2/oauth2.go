// Package oauth2 implements Discord OAuth2 token exchange + user lookup.
package oauth2

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/brzb0/gocord/discord"
)

// Token is an OAuth2 token response.
type Token struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
}

// oauthError is a Discord OAuth2 error response.
type oauthError struct {
	Err            string `json:"error"`
	ErrDescription string `json:"error_description"`
}

func checkStatus(resp *http.Response, body []byte) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	var oe oauthError
	if err := json.Unmarshal(body, &oe); err == nil && oe.Err != "" {
		return fmt.Errorf("oauth2: %s: %s", oe.Err, oe.ErrDescription)
	}
	return fmt.Errorf("oauth2: unexpected status %s", resp.Status)
}

var sharedHTTP = &http.Client{Timeout: 15 * time.Second}

// Exchange exchanges an authorization code for a token.
func Exchange(ctx context.Context, clientID, clientSecret, code, redirectURI string) (*Token, error) {
	if clientID == "" || clientSecret == "" || code == "" || redirectURI == "" {
		return nil, fmt.Errorf("oauth2: clientID, clientSecret, code and redirectURI are all required")
	}
	v := url.Values{}
	v.Set("grant_type", "authorization_code")
	v.Set("code", code)
	v.Set("redirect_uri", redirectURI)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://discord.com/api/v10/oauth2/token", strings.NewReader(v.Encode()))
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(clientID, clientSecret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := sharedHTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err := checkStatus(resp, raw); err != nil {
		return nil, err
	}
	var t Token
	if err := json.Unmarshal(raw, &t); err != nil {
		return nil, err
	}
	if t.AccessToken == "" {
		return nil, fmt.Errorf("oauth2: empty access token in response")
	}
	return &t, nil
}

// User returns the OAuth2 user for a Bearer token.
func User(ctx context.Context, accessToken string) (*discord.User, error) {
	if accessToken == "" {
		return nil, fmt.Errorf("oauth2: empty access token")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://discord.com/api/v10/users/@me", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := sharedHTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err := checkStatus(resp, raw); err != nil {
		return nil, err
	}
	var u discord.User
	if err := json.Unmarshal(raw, &u); err != nil {
		return nil, err
	}
	return &u, nil
}
