# Architecture and API flow

The Python and Go command-line tools audit devices in the Tailscale tailnet
associated with an OAuth client. Each authenticates, retrieves the device
list, evaluates activity and key-expiry timestamps, then prints a text report.
See the [setup guide](quickstart.md) for credentials and usage.

## Architecture

```mermaid
flowchart LR
    operator[Operator] --> python[Python CLI]
    operator --> go[Go CLI]
    python --> pyconfig[Load .env and parse thresholds]
    go --> goconfig[Load .env and parse thresholds]
    subgraph tailscale[Tailscale API]
        oauth[POST /api/v2/oauth/token]
        devices[GET /api/v2/tailnet/-/devices]
    end
    pyconfig -->|client credentials| oauth
    goconfig -->|client credentials| oauth
    oauth -->|access token| python
    oauth -->|access token| go
    python -->|Bearer token| devices
    go -->|Bearer token| devices
    devices -->|JSON device list| validate[Validate response]
    validate --> audit[Audit timestamps and expiry]
    audit --> report[Print counts and per-device flags]
```

The Python implementation is [`python/list_devices.py`](https://github.com/janiebrideau/list-devices-quickstart/blob/main/python/list_devices.py);
it uses `requests` for HTTPS calls and `python-dotenv` to load `.env`. The Go
implementation is [`go/main.go`](https://github.com/janiebrideau/list-devices-quickstart/blob/main/go/main.go); it uses Go's `net/http`,
`encoding/json`, and `godotenv`.

## OAuth authentication

Both implementations read `TS_OAUTH_CLIENT_ID` and
`TS_OAUTH_CLIENT_SECRET`. Values already set in the process environment take
precedence over values in `.env`. Python's `load_dotenv()` runs when the module
loads. The Go CLI searches for `.env` in its current directory and then its
parent directory. Missing credentials stop the run with an error.

Each CLI sends a form-encoded `POST` to
`https://api.tailscale.com/api/v2/oauth/token` and reads `access_token` from the
JSON response. The request has a 10-second timeout. HTTP errors stop the run;
neither implementation retries requests or caches tokens.

## Device API request and response

Each CLI sends a `GET` request to
`https://api.tailscale.com/api/v2/tailnet/-/devices`, with the token in the
`Authorization: Bearer` header. Tailscale interprets `-` as the tailnet
associated with the token. This request also has a 10-second timeout.

The response must be a JSON object with a `devices` array, and every array item
must be an object. Otherwise, processing stops with an error.

A live response inspected on 2026-12-19 confirmed those top-level and device
fields. Each observed device included `hostname`, `name`, `os`, `lastSeen`,
`expires`, and `keyExpiryDisabled`. The two date fields were timezone-aware ISO
8601 strings; `keyExpiryDisabled` was `false` for both devices. A redacted
example of the fields used by the audit:

```json
{
  "devices": [
    {
      "hostname": "<hostname>",
      "name": "<device DNS name>",
      "os": "<operating system>",
      "lastSeen": "<ISO-8601 timestamp with timezone>",
      "expires": "<ISO-8601 timestamp with timezone>",
      "keyExpiryDisabled": false
    }
  ]
}
```

The API also returns metadata, including `machineKey` and `nodeKey`. Neither
audit reads or prints those fields.

## Device processing and audit

Both CLIs accept positive whole-number thresholds through `--stale-days` and
`--expiry-days`. Defaults are 90 and 30 days. Each audit compares parsed
timestamps in UTC.

For each device, the audit:

1. Uses `hostname`, falling back to `name`, then `id`, for its report label.
2. Parses `lastSeen` and flags the device when its timestamp falls on or before
   the stale cutoff (`now - stale_days`).
3. Checks `keyExpiryDisabled`. If true, it reports expiry as disabled. If the
   field is missing or not a boolean, it reports the expiry status as
   unavailable.
4. When `keyExpiryDisabled` is false, it parses `expires`. It flags an expired
   key separately from a key expiring within the configured window
   (`now + expiry_days`).
5. Keeps both stale and key-expiry flags when a device meets both conditions.

Missing timestamps appear as unknown or unavailable, not as stale or expiring.
Invalid timestamp formats and timestamps without a timezone stop the run
instead of producing a misleading audit result.

## Report

Each CLI prints the device total and separate counts for stale devices, keys
expiring soon, and expired keys. It then prints one line per device with its
name, operating system, last-seen time, key-expiry status, and flags. An empty
API list produces a `No devices found.` message.

HTTP errors, missing credentials, malformed API responses, and invalid
timestamps stop the run with an error; neither implementation prints a
success-shaped report after a failure. Python exposes a traceback, while Go
prints an error message to standard error.
