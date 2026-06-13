package appwrite

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	SyntheticPhoneHost       = "phone.maison-adrar.app"
	SyntheticPhoneLegacyHost = "phone.maison-adrar.local"
)

// Client talks to Appwrite REST (Users API + account validation).
type Client struct {
	Endpoint  string
	ProjectID string
	APIKey    string
	HTTP      *http.Client
}

func NewClient(endpoint, projectID, apiKey string) *Client {
	endpoint = strings.TrimRight(strings.TrimSpace(endpoint), "/")
	projectID = strings.TrimSpace(projectID)
	apiKey = strings.TrimSpace(apiKey)
	httpClient := &http.Client{Timeout: 8 * time.Second}
	return &Client{
		Endpoint:  endpoint,
		ProjectID: projectID,
		APIKey:    apiKey,
		HTTP:      httpClient,
	}
}

func (c *Client) configured() bool {
	return c != nil && c.Endpoint != "" && c.ProjectID != ""
}

// SyntheticEmailFromPhone matches the mobile Appwrite identifier for phone sign-up.
func SyntheticEmailFromPhone(phone string) string {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, strings.TrimSpace(phone))
	if digits == "" {
		return ""
	}
	if strings.HasPrefix(digits, "222") {
		// already includes country code
	} else if strings.HasPrefix(digits, "0") {
		digits = "222" + strings.TrimPrefix(digits, "0")
	} else {
		digits = "222" + digits
	}
	return fmt.Sprintf("p%s@%s", digits, SyntheticPhoneHost)
}

// IdentifierCandidates returns DB / Appwrite lookup keys for a phone or email login.
func IdentifierCandidates(email, phone string) []string {
	out := make([]string, 0, 6)
	if email = strings.TrimSpace(email); email != "" {
		out = append(out, email)
		return out
	}
	phone = strings.TrimSpace(phone)
	if phone == "" {
		return out
	}
	synth := SyntheticEmailFromPhone(phone)
	if synth != "" {
		out = append(out, synth)
	}
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, phone)
	if digits != "" {
		out = append(out, fmt.Sprintf("%s@%s", digits, SyntheticPhoneLegacyHost))
	}
	if strings.HasPrefix(phone, "+") {
		out = append(out, phone)
	} else if digits != "" {
		out = append(out, "+"+digits)
	}
	seen := map[string]struct{}{}
	uniq := make([]string, 0, len(out))
	for _, v := range out {
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		uniq = append(uniq, v)
	}
	return uniq
}

type accountResponse struct {
	ID    string  `json:"$id"`
	Email *string `json:"email"`
	Phone *string `json:"phone"`
}

// ValidateJWT calls GET /account with X-Appwrite-JWT.
func (c *Client) ValidateJWT(ctx context.Context, jwt string) (*accountResponse, error) {
	if !c.configured() {
		return nil, fmt.Errorf("appwrite not configured")
	}
	jwt = strings.TrimSpace(jwt)
	if jwt == "" {
		return nil, fmt.Errorf("missing jwt")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.Endpoint+"/account", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Appwrite-Project", c.ProjectID)
	req.Header.Set("X-Appwrite-JWT", jwt)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("appwrite account status %d: %s", resp.StatusCode, string(body))
	}
	var acct accountResponse
	if err := json.Unmarshal(body, &acct); err != nil {
		return nil, err
	}
	if acct.ID == "" {
		return nil, fmt.Errorf("appwrite account missing id")
	}
	return &acct, nil
}

type usersListResponse struct {
	Total int `json:"total"`
}

// UserExistsByEmail uses the Users API (server API key) when configured.
func (c *Client) UserExistsByEmail(ctx context.Context, email string) (bool, error) {
	email = strings.TrimSpace(email)
	if email == "" || !c.configured() || strings.TrimSpace(c.APIKey) == "" {
		return false, nil
	}
	q := fmt.Sprintf(`equal("email",["%s"])`, email)
	u := fmt.Sprintf("%s/users?queries[]=%s", c.Endpoint, url.QueryEscape(q))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("X-Appwrite-Project", c.ProjectID)
	req.Header.Set("X-Appwrite-Key", c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("appwrite users status %d: %s", resp.StatusCode, string(body))
	}
	var listed usersListResponse
	if err := json.Unmarshal(body, &listed); err != nil {
		return false, err
	}
	return listed.Total > 0, nil
}

type emailSessionResponse struct {
	UserID string `json:"userId"`
}

// LoginResult is returned after a successful Appwrite email/password check.
type LoginResult struct {
	UserID string
	Email  *string
}

// LoginWithEmailPassword verifies credentials against Appwrite (for users without a local password_hash).
func (c *Client) LoginWithEmailPassword(ctx context.Context, email, password string) (*LoginResult, error) {
	email = strings.TrimSpace(email)
	password = strings.TrimSpace(password)
	if email == "" || password == "" {
		return nil, fmt.Errorf("email and password required")
	}
	if !c.configured() {
		return nil, fmt.Errorf("appwrite not configured")
	}
	payload, err := json.Marshal(map[string]string{
		"email":    email,
		"password": password,
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint+"/account/sessions/email", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Appwrite-Project", c.ProjectID)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("invalid credentials")
	}
	var session emailSessionResponse
	if err := json.Unmarshal(body, &session); err != nil {
		return nil, err
	}
	if session.UserID == "" {
		return nil, fmt.Errorf("invalid credentials")
	}
	emailCopy := email
	return &LoginResult{
		UserID: session.UserID,
		Email:  &emailCopy,
	}, nil
}
