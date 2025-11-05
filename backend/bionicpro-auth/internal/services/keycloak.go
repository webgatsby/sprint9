package services

import (
	"bionicpro-auth/internal/config"
	"bionicpro-auth/internal/models"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type KeycloakService struct {
	config *config.KeycloakConfig
	client *http.Client
}

func NewKeycloakService(cfg *config.KeycloakConfig) *KeycloakService {
	return &KeycloakService{
		config: cfg,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (k *KeycloakService) ExchangeCodeForToken(ctx context.Context, code, redirectURI string) (*models.TokenResponse, error) {
	tokenURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token", k.config.URL, k.config.Realm)

	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("client_id", k.config.ClientID)
	data.Set("client_secret", k.config.Secret)
	data.Set("code", code)
	data.Set("redirect_uri", redirectURI)

	req, err := http.NewRequestWithContext(ctx, "POST", tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := k.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("token exchange failed: %s", string(body))
	}

	var tokenResp models.TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, err
	}

	return &tokenResp, nil
}

func (k *KeycloakService) RefreshToken(ctx context.Context, refreshToken string) (*models.TokenResponse, error) {
	tokenURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token", k.config.URL, k.config.Realm)

	data := url.Values{}
	data.Set("grant_type", "refresh_token")
	data.Set("client_id", k.config.ClientID)
	data.Set("client_secret", k.config.Secret)
	data.Set("refresh_token", refreshToken)

	req, err := http.NewRequestWithContext(ctx, "POST", tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := k.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("token refresh failed: %s", string(body))
	}

	var tokenResp models.TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, err
	}

	return &tokenResp, nil
}

func (k *KeycloakService) GetUserInfo(ctx context.Context, accessToken string) (*models.UserInfo, error) {
	userInfoURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/userinfo", k.config.URL, k.config.Realm)

	req, err := http.NewRequestWithContext(ctx, "GET", userInfoURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := k.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("user info request failed: %s", string(body))
	}

	var userInfo map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		return nil, err
	}

	log.Println("userInfo", userInfo)

	info := &models.UserInfo{
		ID:       getString(userInfo, "sub"),
		Username: getString(userInfo, "preferred_username"),
		Email:    getString(userInfo, "email"),
	}

	if userIDStr := getString(userInfo, "user_id"); userIDStr != "" {
		if userID, err := parseInt(userIDStr); err == nil {
			info.UserID = userID
		}
	}

	if crmUserIDStr := getString(userInfo, "crm_user_id"); crmUserIDStr != "" {
		if crmUserID, err := parseInt(crmUserIDStr); err == nil {
			info.CRMUserID = &crmUserID
		}
	}

	if roles, ok := userInfo["roles"].([]interface{}); ok {
		for _, role := range roles {
			if roleStr, ok := role.(string); ok {
				info.Roles = append(info.Roles, roleStr)
			}
		}
	}

	return info, nil
}

func (k *KeycloakService) Logout(ctx context.Context, refreshToken string) error {
	logoutURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/logout", k.config.URL, k.config.Realm)

	data := url.Values{}
	data.Set("client_id", k.config.ClientID)
	data.Set("client_secret", k.config.Secret)
	data.Set("refresh_token", refreshToken)

	req, err := http.NewRequestWithContext(ctx, "POST", logoutURL, strings.NewReader(data.Encode()))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := k.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("logout failed: %s", string(body))
	}

	return nil
}

func getString(m map[string]interface{}, key string) string {
	if val, ok := m[key].(string); ok {
		return val
	}
	return ""
}

func parseInt(s string) (int, error) {
	var result int
	_, err := fmt.Sscanf(s, "%d", &result)
	return result, err
}
