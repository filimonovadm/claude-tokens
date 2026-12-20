// Package claude is a minimal client for the usage-limit endpoint of the
// claude.ai web app.
//
// The endpoint is undocumented and may change without notice.
package claude

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// DefaultBaseURL is the claude.ai web origin.
const DefaultBaseURL = "https://claude.ai"

// ErrUnauthorized means the session cookie was rejected.
var ErrUnauthorized = errors.New("session rejected by claude.ai (signed out or expired)")

// CookieSource returns the value for the Cookie request header. It is called
// on first use and again after the server rejects the current cookie.
type CookieSource func(ctx context.Context) (string, error)

// Limit is one rolling usage window.
type Limit struct {
	Utilization float64   `json:"utilization"` // percent, 0–100
	ResetsAt    time.Time `json:"resets_at"`
}

// Usage holds the windows reported by the server; absent windows are nil.
type Usage struct {
	FiveHour *Limit `json:"five_hour"`
	SevenDay *Limit `json:"seven_day"`
}

// Client fetches usage data. It is safe for concurrent use.
type Client struct {
	baseURL   string
	http      *http.Client
	cookies   CookieSource
	userAgent string

	mu      sync.Mutex
	cookie  string
	orgUUID string
}

// New returns a client that authenticates with cookies from src.
func New(src CookieSource, userAgent string) *Client {
	return &Client{
		baseURL:   DefaultBaseURL,
		http:      &http.Client{Timeout: 15 * time.Second},
		cookies:   src,
		userAgent: userAgent,
	}
}

// WithBaseURL overrides the server origin (used in tests).
func (c *Client) WithBaseURL(u string) *Client {
	c.baseURL = strings.TrimRight(u, "/")
	return c
}

// Usage returns the current usage. If the session is rejected, the cookie
// is re-read from the source and the request is retried once.
func (c *Client) Usage(ctx context.Context) (*Usage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	u, err := c.usage(ctx)
	if errors.Is(err, ErrUnauthorized) {
		c.cookie, c.orgUUID = "", ""
		u, err = c.usage(ctx)
	}
	return u, err
}

func (c *Client) usage(ctx context.Context) (*Usage, error) {
	if c.cookie == "" {
		ck, err := c.cookies(ctx)
		if err != nil {
			return nil, fmt.Errorf("get session cookie: %w", err)
		}
		c.cookie = ck
	}
	if c.orgUUID == "" {
		org, err := c.fetchOrgUUID(ctx)
		if err != nil {
			return nil, err
		}
		c.orgUUID = org
	}

	var u Usage
	if err := c.getJSON(ctx, "/api/organizations/"+c.orgUUID+"/usage", &u); err != nil {
		return nil, fmt.Errorf("fetch usage: %w", err)
	}
	return &u, nil
}

func (c *Client) fetchOrgUUID(ctx context.Context) (string, error) {
	var orgs []struct {
		UUID string `json:"uuid"`
	}
	if err := c.getJSON(ctx, "/api/organizations", &orgs); err != nil {
		return "", fmt.Errorf("fetch organizations: %w", err)
	}
	for _, o := range orgs {
		if o.UUID != "" {
			return o.UUID, nil
		}
	}
	return "", errors.New("account has no organizations")
}

func (c *Client) getJSON(ctx context.Context, path string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Cookie", c.cookie)
	req.Header.Set("Accept", "application/json")
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return fmt.Errorf("%w (HTTP %d)", ErrUnauthorized, resp.StatusCode)
	case resp.StatusCode != http.StatusOK:
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(snippet)))
	}
	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}
