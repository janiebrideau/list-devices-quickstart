package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestAuditDevicesFlagsStaleAndSoonToExpireAtThresholds(t *testing.T) {
	now := time.Date(2025, time.April, 1, 0, 0, 0, 0, time.UTC)
	lastSeen := "2025-01-01T00:00:00Z"
	expires := "2025-05-01T00:00:00Z"
	devices := []device{{
		Hostname:          "stale.example.ts.net",
		OS:                "linux",
		LastSeen:          &lastSeen,
		Expires:           &expires,
		KeyExpiryDisabled: json.RawMessage("false"),
	}}

	audits, err := auditDevices(devices, 90, 30, now)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(audits[0].flags, ", "), "not seen in 90+ days, key expires within 30 days"; got != want {
		t.Fatalf("flags = %q, want %q", got, want)
	}
	if got, want := audits[0].keyExpiryStatus, "expires within 30 days (2025-05-01T00:00:00Z)"; got != want {
		t.Fatalf("key expiry status = %q, want %q", got, want)
	}
}

func TestAuditDevicesHandlesDisabledExpiredAndMissingExpiryState(t *testing.T) {
	now := time.Date(2025, time.April, 1, 0, 0, 0, 0, time.UTC)
	expired := "2025-03-31T23:59:59Z"
	devices := []device{
		{Hostname: "disabled", KeyExpiryDisabled: json.RawMessage("true")},
		{Hostname: "expired", KeyExpiryDisabled: json.RawMessage("false"), Expires: &expired},
		{Hostname: "unknown"},
		{Hostname: "non-boolean", KeyExpiryDisabled: json.RawMessage(`"false"`)},
	}

	audits, err := auditDevices(devices, 90, 30, now)
	if err != nil {
		t.Fatal(err)
	}
	if audits[0].keyExpiryStatus != "disabled" || len(audits[0].flags) != 0 {
		t.Fatalf("disabled expiry = %#v", audits[0])
	}
	if audits[1].keyExpiryStatus != "expired on 2025-03-31T23:59:59Z" ||
		strings.Join(audits[1].flags, ", ") != "key expired" {
		t.Fatalf("expired key = %#v", audits[1])
	}
	if audits[2].keyExpiryStatus != "status unavailable" {
		t.Fatalf("missing expiry state = %q, want status unavailable", audits[2].keyExpiryStatus)
	}
	if audits[3].keyExpiryStatus != "status unavailable" {
		t.Fatalf("non-boolean expiry state = %q, want status unavailable", audits[3].keyExpiryStatus)
	}
}

func TestAuditDevicesRejectsInvalidTimestampAndThreshold(t *testing.T) {
	now := time.Date(2025, time.April, 1, 0, 0, 0, 0, time.UTC)
	naiveTimestamp := "2025-04-01T00:00:00"
	_, err := auditDevices([]device{{LastSeen: &naiveTimestamp}}, 90, 30, now)
	if err == nil || !strings.Contains(err.Error(), "timezone-aware") {
		t.Fatalf("expected timezone error, got %v", err)
	}
	if _, err := auditDevices(nil, 0, 30, now); err == nil {
		t.Fatal("expected invalid threshold error")
	}
}

func TestPrintReportSummarizesDeviceFlags(t *testing.T) {
	lastSeen := time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC)
	audits := []deviceAudit{{
		name:            "stale.example.ts.net",
		operatingSystem: "linux",
		lastSeen:        &lastSeen,
		keyExpiryStatus: "expires within 30 days (2025-05-01T00:00:00Z)",
		flags:           []string{"not seen in 90+ days", "key expires within 30 days"},
	}}
	var output bytes.Buffer
	if err := printReport(&output, audits, 90, 30); err != nil {
		t.Fatal(err)
	}
	want := "Device audit: 1 devices; 1 stale; 1 expiring soon; 0 expired.\n" +
		"Thresholds: not seen in 90+ days; key expiry within 30 days.\n" +
		"- stale.example.ts.net (linux); last seen: 2025-01-01T00:00:00Z; " +
		"key: expires within 30 days (2025-05-01T00:00:00Z); " +
		"flags: not seen in 90+ days, key expires within 30 days\n"
	if output.String() != want {
		t.Fatalf("report = %q, want %q", output.String(), want)
	}
}

func TestGetAccessTokenPostsCredentialsAsFormData(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/oauth/token" {
			t.Errorf("request = %s %s, want POST /oauth/token", r.Method, r.URL.Path)
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		if got := r.Form.Get("client_id"); got != "client-id" {
			t.Errorf("client_id = %q, want client-id", got)
		}
		if got := r.Form.Get("client_secret"); got != "client-secret" {
			t.Errorf("client_secret = %q, want client-secret", got)
		}
		fmt.Fprint(w, `{"access_token":"test-token"}`)
	}))
	defer server.Close()

	client := newAPIClient(server.URL, server.Client())
	token, err := client.getAccessToken(context.Background(), "client-id", "client-secret")
	if err != nil {
		t.Fatal(err)
	}
	if token != "test-token" {
		t.Fatalf("token = %q, want test-token", token)
	}
}

func TestListDevicesUsesBearerTokenAndValidatesResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/tailnet/-/devices" {
			t.Errorf("request = %s %s, want GET /tailnet/-/devices", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("Authorization = %q, want Bearer test-token", got)
		}
		fmt.Fprint(w, `{"devices":[{"hostname":"device.example.ts.net","lastSeen":"2025-03-31T00:00:00Z","keyExpiryDisabled":false,"expires":"2025-05-01T00:00:00Z"}]}`)
	}))
	defer server.Close()

	client := newAPIClient(server.URL, server.Client())
	devices, err := client.listDevices(context.Background(), "test-token")
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 1 || devices[0].Hostname != "device.example.ts.net" {
		t.Fatalf("devices = %#v", devices)
	}
}

func TestListDevicesRejectsNonObjectItemsAndMalformedArray(t *testing.T) {
	for _, body := range []string{
		`{"devices":[null]}`,
		`{"devices":{}}`,
	} {
		t.Run(url.QueryEscape(body), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, body)
			}))
			defer server.Close()

			client := newAPIClient(server.URL, server.Client())
			if _, err := client.listDevices(context.Background(), "token"); err == nil {
				t.Fatalf("expected an error for response %s", body)
			}
		})
	}
}
