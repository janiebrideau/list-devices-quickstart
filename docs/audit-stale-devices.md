# Audit stale devices

This repository implements the same Tailscale device audit in Python and Go.
Both versions use the same credentials, API endpoints, default thresholds,
date rules, and report format. Choose either CLI; you do not need a local
Tailscale client.

## 1. Prepare

Complete the [Quickstart](quickstart.md) to install a CLI and configure OAuth
credentials with permission to read devices in your tailnet.

## 2. Run the audit

Run either command from the repository root. Both thresholds must be positive
whole numbers.

### Python

```sh
python python/list_devices.py --stale-days 90 --expiry-days 30
```

### Go

```sh
cd go
go run . --stale-days 90 --expiry-days 30
```

The defaults are 90 days for stale devices and 30 days for expiring keys, so
you can omit both flags to use the default windows.

## 3. Review the report

The report shows the device total and counts for stale devices, keys expiring
soon, and expired keys. Each device line includes its name, operating system,
last-seen time, key status, and flags.

Example output (fake device names and illustrative timestamps):

```text
Device audit: 2 devices; 1 stale; 0 expiring soon; 0 expired.
Thresholds: not seen in 90+ days; key expiry within 30 days.
- laptop-demo (Linux); last seen: 2026-07-01T10:00:00Z; key: disabled; flags: not seen in 90+ days
- desktop-demo (macOS); last seen: 2026-12-19T10:00:00Z; key: disabled; flags: none
```

In this example, the audit flags `laptop-demo` because its last-seen time
falls outside the 90-day window. The audit excludes it from the expiring-key
count because `keyExpiryDisabled` is `true`. The sample is illustrative; real
counts and timestamps depend on the current device list.

## Audit behavior

| Area | Behavior |
| --- | --- |
| Authentication | OAuth client credentials from `TS_OAUTH_CLIENT_ID` and `TS_OAUTH_CLIENT_SECRET`; request a fresh token for each run. |
| Device API | `GET /api/v2/tailnet/-/devices` with a bearer token. |
| Timeout | 10 seconds per HTTP request; no automatic retries. |
| Thresholds | `--stale-days` defaults to 90; `--expiry-days` defaults to 30. Both must be positive whole numbers. |
| Audit | Flag stale devices, expiring keys, and expired keys; report key-expiry-disabled and unavailable states separately. |
| Data handling | Parse timezone-aware ISO 8601 timestamps and compare in UTC. Ignore sensitive API fields not needed by the report. |

Missing timestamps appear as unknown or unavailable, not as stale or expiring.
Invalid timestamp formats and timestamps without a timezone stop the run.

## Implementation differences

| Concern | Python | Go |
| --- | --- | --- |
| Source | [`python/list_devices.py`](https://github.com/janiebrideau/list-devices-quickstart/blob/main/python/list_devices.py) | [`go/main.go`](https://github.com/janiebrideau/list-devices-quickstart/blob/main/go/main.go) |
| Runtime | Python 3.12 or newer supported by the environment | Go 1.27 or newer |
| HTTP and JSON | `requests` and Python dictionaries | Standard `net/http` and typed structs with `encoding/json` |
| `.env` loading | Python calls `load_dotenv()` when it imports `python/list_devices.py` | `godotenv` searches the current directory and its parent |
| Dependencies | Install with `python -m pip install -r python/requirements.txt` | Go resolves the `godotenv` module from `go/go.mod` |
| Errors | Python exceptions and traceback | Concise error written to standard error |
| Tests | `unittest` | Go's standard `testing` package and `httptest` |

The [Quickstart](quickstart.md) includes commands for running the
implementation tests.

The API response includes fields beyond those required for the audit. Both
implementations select the report fields and do not print `machineKey`,
`nodeKey`, or other unused metadata.
