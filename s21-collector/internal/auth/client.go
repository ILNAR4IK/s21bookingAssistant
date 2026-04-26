package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"
)

type AuthClient struct {
	client *http.Client
}

func NewAuthClient() *AuthClient {
	jar, _ := cookiejar.New(nil)
	return &AuthClient{
		client: &http.Client{
			Timeout: 15 * time.Second,
			Jar:     jar,
		},
	}
}

func (c *AuthClient) Login(login, password string) (string, error) {
	authURL := "https://auth.21-school.ru/auth/realms/EduPowerKeycloak/protocol/openid-connect/token"
	data := url.Values{}
	data.Set("client_id", "s21-open-api")
	data.Set("username", login)
	data.Set("password", password)
	data.Set("grant_type", "password")

	req, err := http.NewRequest("POST", authURL, strings.NewReader(data.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Ошибка авторизации: статус %d", resp.StatusCode)
	}

	var result struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("ошибка декодирования JSON: %v", err)
	}

	return result.AccessToken, nil
}
