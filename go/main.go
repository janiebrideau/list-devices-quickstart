package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	apiBaseURL     = "https://api.tailscale.com/api/v2"
	requestTimeout = 10 * time.Second
)

type device struct {
	Hostname          string          `json:"hostname"`
	Name              string          `json:"name"`
	ID                string          `json:"id"`
	OS                string          `json:"os"`
	LastSeen          *string         `json:"lastSeen"`
	Expires           *string         `json:"expires"`
	KeyExpiryDisabled json.RawMessage `json:"keyExpiryDisabled"`
}

type deviceAudit struct {
	name            string
	operatingSystem string
	lastSeen        *time.Time
	keyExpiryStatus string
	flags           []string
}

type apiClient struct {
	baseURL    string
	httpClient *http.Client
}

func newAPIClient(baseURL string, httpClient *http.Client) *apiClient {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: requestTimeout}
	}
	return &apiClient{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: httpClient,
	}
}

func (c *apiClient) getAccessToken(ctx context.Context, clientID, clientSecret string) (string, error) {
	form := url.Values{
		"client_id":     {clientID},
		"client_secret": {clientSecret},
	}
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/oauth/token",
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		return "", fmt.Errorf("create OAuth token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("OAuth token request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf("OAuth token request returned HTTP %d", resp.StatusCode)
	}

	var payload struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", fmt.Errorf("decode OAuth token response: %w", err)
	}
	if payload.AccessToken == "" {
		return "", errors.New("OAuth token response has no access_token")
	}
	return payload.AccessToken, nil
}

func (c *apiClient) listDevices(ctx context.Context, token string) ([]device, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.baseURL+"/tailnet/-/devices",
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create device list request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("device list request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("device list request returned HTTP %d", resp.StatusCode)
	}

	var payload struct {
		Devices json.RawMessage `json:"devices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode device list response: %w", err)
	}
	if len(payload.Devices) == 0 || bytes.Equal(bytes.TrimSpace(payload.Devices), []byte("null")) {
		return nil, errors.New("device list response must contain a devices array")
	}

	var rawDevices []json.RawMessage
	if err := json.Unmarshal(payload.Devices, &rawDevices); err != nil {
		return nil, errors.New("device list response must contain a devices array")
	}

	devices := make([]device, 0, len(rawDevices))
	for index, raw := range rawDevices {
		raw = bytes.TrimSpace(raw)
		if len(raw) == 0 || raw[0] != '{' {
			return nil, fmt.Errorf("device at index %d must be an object", index)
		}
		var item device
		if err := json.Unmarshal(raw, &item); err != nil {
			return nil, fmt.Errorf("decode device at index %d: %w", index, err)
		}
		devices = append(devices, item)
	}
	return devices, nil
}

func auditDevices(devices []device, staleDays, expiryDays int, now time.Time) ([]deviceAudit, error) {
	if staleDays <= 0 || expiryDays <= 0 {
		return nil, errors.New("stale and expiry thresholds must be positive numbers of days")
	}

	currentTime := now.UTC()
	staleCutoff := currentTime.Add(-time.Duration(staleDays) * 24 * time.Hour)
	expiryCutoff := currentTime.Add(time.Duration(expiryDays) * 24 * time.Hour)
	audits := make([]deviceAudit, 0, len(devices))

	for _, item := range devices {
		name := item.Hostname
		if name == "" {
			name = item.Name
		}
		if name == "" {
			name = item.ID
		}
		if name == "" {
			name = "unknown device"
		}
		operatingSystem := item.OS
		if operatingSystem == "" {
			operatingSystem = "unknown OS"
		}

		lastSeen, err := parseTimestamp(item.LastSeen, "lastSeen", name)
		if err != nil {
			return nil, err
		}
		result := deviceAudit{
			name:            name,
			operatingSystem: operatingSystem,
			lastSeen:        lastSeen,
			flags:           []string{},
		}
		if lastSeen != nil && !lastSeen.After(staleCutoff) {
			result.flags = append(result.flags, fmt.Sprintf("not seen in %d+ days", staleDays))
		}

		expiryDisabled, hasBooleanExpiryStatus := parseBoolean(item.KeyExpiryDisabled)
		switch {
		case !hasBooleanExpiryStatus:
			result.keyExpiryStatus = "status unavailable"
		case expiryDisabled:
			result.keyExpiryStatus = "disabled"
		default:
			expires, err := parseTimestamp(item.Expires, "expires", name)
			if err != nil {
				return nil, err
			}
			switch {
			case expires == nil:
				result.keyExpiryStatus = "date unavailable"
			case !expires.After(currentTime):
				result.keyExpiryStatus = "expired on " + formatTimestamp(*expires)
				result.flags = append(result.flags, "key expired")
			case !expires.After(expiryCutoff):
				result.keyExpiryStatus = fmt.Sprintf(
					"expires within %d days (%s)",
					expiryDays,
					formatTimestamp(*expires),
				)
				result.flags = append(result.flags, fmt.Sprintf("key expires within %d days", expiryDays))
			default:
				result.keyExpiryStatus = "expires " + formatTimestamp(*expires)
			}
		}
		audits = append(audits, result)
	}
	return audits, nil
}

func parseBoolean(value json.RawMessage) (bool, bool) {
	switch string(bytes.TrimSpace(value)) {
	case "true":
		return true, true
	case "false":
		return false, true
	default:
		return false, false
	}
}

func parseTimestamp(value *string, field, deviceName string) (*time.Time, error) {
	if value == nil || *value == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, *value)
	if err != nil {
		return nil, fmt.Errorf("%s for %q is not a valid timezone-aware ISO-8601 timestamp: %q", field, deviceName, *value)
	}
	parsed = parsed.UTC()
	return &parsed, nil
}

func formatTimestamp(value time.Time) string {
	return value.UTC().Format("2006-01-02T15:04:05Z")
}

func printReport(out io.Writer, audits []deviceAudit, staleDays, expiryDays int) error {
	staleCount, expiringCount, expiredCount := 0, 0, 0
	for _, audit := range audits {
		for _, flag := range audit.flags {
			switch {
			case strings.HasPrefix(flag, "not seen in "):
				staleCount++
			case strings.HasPrefix(flag, "key expires within "):
				expiringCount++
			case flag == "key expired":
				expiredCount++
			}
		}
	}

	if _, err := fmt.Fprintf(
		out,
		"Device audit: %d devices; %d stale; %d expiring soon; %d expired.\n",
		len(audits),
		staleCount,
		expiringCount,
		expiredCount,
	); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(
		out,
		"Thresholds: not seen in %d+ days; key expiry within %d days.\n",
		staleDays,
		expiryDays,
	); err != nil {
		return err
	}
	if len(audits) == 0 {
		_, err := fmt.Fprintln(out, "No devices found.")
		return err
	}

	for _, audit := range audits {
		lastSeen := "unknown"
		if audit.lastSeen != nil {
			lastSeen = formatTimestamp(*audit.lastSeen)
		}
		flags := "none"
		if len(audit.flags) > 0 {
			flags = strings.Join(audit.flags, ", ")
		}
		if _, err := fmt.Fprintf(
			out,
			"- %s (%s); last seen: %s; key: %s; flags: %s\n",
			audit.name,
			audit.operatingSystem,
			lastSeen,
			audit.keyExpiryStatus,
			flags,
		); err != nil {
			return err
		}
	}
	return nil
}

func loadDotEnv() error {
	for _, path := range []string{".env", "../.env"} {
		err := godotenv.Load(path)
		if err == nil {
			return nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("load %s: %w", path, err)
		}
	}
	return nil
}

func run(staleDays, expiryDays int) error {
	if err := loadDotEnv(); err != nil {
		return err
	}
	clientID := os.Getenv("TS_OAUTH_CLIENT_ID")
	clientSecret := os.Getenv("TS_OAUTH_CLIENT_SECRET")
	if clientID == "" || clientSecret == "" {
		return errors.New("set TS_OAUTH_CLIENT_ID and TS_OAUTH_CLIENT_SECRET in .env or the environment")
	}

	ctx := context.Background()
	client := newAPIClient(apiBaseURL, &http.Client{Timeout: requestTimeout})
	token, err := client.getAccessToken(ctx, clientID, clientSecret)
	if err != nil {
		return err
	}
	devices, err := client.listDevices(ctx, token)
	if err != nil {
		return err
	}
	audits, err := auditDevices(devices, staleDays, expiryDays, time.Now())
	if err != nil {
		return err
	}
	return printReport(os.Stdout, audits, staleDays, expiryDays)
}

func main() {
	staleDays := flag.Int("stale-days", 90, "flag devices not seen in this many days")
	expiryDays := flag.Int("expiry-days", 30, "flag keys expiring within this many days")
	flag.Parse()
	if *staleDays <= 0 || *expiryDays <= 0 {
		fmt.Fprintln(os.Stderr, "stale and expiry thresholds must be positive whole numbers of days")
		os.Exit(2)
	}
	if err := run(*staleDays, *expiryDays); err != nil {
		fmt.Fprintf(os.Stderr, "list-devices: %v\n", err)
		os.Exit(1)
	}
}
