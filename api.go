package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const baseURL = "https://claude.ai"

type Claim struct {
	Utilization float64 `json:"utilization"`
	ResetsAt    string  `json:"resets_at"`
	Status      string  `json:"status"` // "within_limit", "approaching_limit", "exceeded_limit"
}

type UsageData struct {
	FiveHour *Claim `json:"five_hour"`
	SevenDay *Claim `json:"seven_day"`
}

type Organization struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

type Membership struct {
	Organization Organization `json:"organization"`
}

type Account struct {
	UUID        string       `json:"uuid"`
	Memberships []Membership `json:"memberships"`
}

type BootstrapResponse struct {
	Account Account `json:"account"`
}

// OrganizationsResponse is used by /api/organizations endpoint
type OrganizationsResponse []Organization

func newHTTPClient() *http.Client {
	return &http.Client{Timeout: 15 * time.Second}
}

func doRequest(client *http.Client, cfg *Config, method, url string) ([]byte, error) {
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Cookie", cfg.resolvedCookies)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Referer", "https://claude.ai/")
	req.Header.Set("Origin", "https://claude.ai")
	req.Header.Set("anthropic-client-platform", "web_claude_ai")
	req.Header.Set("anthropic-client-sha", "unknown")
	req.Header.Set("anthropic-client-version", "unknown")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode == 401 || resp.StatusCode == 403 {
		snippet := string(body)
		if len(snippet) > 300 {
			snippet = snippet[:300]
		}
		return nil, fmt.Errorf("HTTP %d — check config.json auth\nResponse: %s", resp.StatusCode, snippet)
	}
	if resp.StatusCode != 200 {
		snippet := string(body)
		if len(snippet) > 200 {
			snippet = snippet[:200]
		}
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, snippet)
	}

	return body, nil
}

func fetchOrgUUID(client *http.Client, cfg *Config) (string, error) {
	// Try /api/organizations first (simpler endpoint)
	body, err := doRequest(client, cfg, "GET", baseURL+"/api/organizations")
	if err == nil {
		var orgs OrganizationsResponse
		if jsonErr := json.Unmarshal(body, &orgs); jsonErr == nil && len(orgs) > 0 && orgs[0].UUID != "" {
			return orgs[0].UUID, nil
		}
	}

	// Fall back to bootstrap endpoint
	body, err = doRequest(client, cfg, "GET", baseURL+"/api/bootstrap?statsig_hashing_algorithm=djb2")
	if err != nil {
		return "", fmt.Errorf("fetch account info: %w", err)
	}

	var boot BootstrapResponse
	if jsonErr := json.Unmarshal(body, &boot); jsonErr != nil {
		return "", fmt.Errorf("parse response: %w", jsonErr)
	}

	if len(boot.Account.Memberships) > 0 {
		uuid := boot.Account.Memberships[0].Organization.UUID
		if uuid != "" {
			return uuid, nil
		}
	}

	return "", fmt.Errorf("could not find organization UUID in API response")
}

func fetchUsage(client *http.Client, cfg *Config, orgUUID string) (*UsageData, error) {
	url := fmt.Sprintf("%s/api/organizations/%s/usage", baseURL, orgUUID)
	body, err := doRequest(client, cfg, "GET", url)
	if err != nil {
		return nil, fmt.Errorf("fetch usage: %w", err)
	}

	var usage UsageData
	if err := json.Unmarshal(body, &usage); err != nil {
		return nil, fmt.Errorf("parse usage response: %w", err)
	}

	return &usage, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
