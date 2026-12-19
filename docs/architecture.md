# Architecture and API flow

This application audits devices in the Tailscale tailnet associated with an
OAuth client. The CLI authenticates, retrieves the device list, evaluates
activity and key-expiry timestamps, then prints a text report. See the
[setup guide](../README.md) for credentials and usage.

## Architecture

```mermaid
flowchart LR
    operator[Operator] --> cli[Python CLI]
    cli --> config[Load .env and parse thresholds]
    subgraph tailscale[Tailscale API]
        oauth[POST /api/v2/oauth/token]
        devices[GET /api/v2/tailnet/-/devices]
    end
    config -->|client credentials| oauth
    oauth -->|access token| cli
    cli -->|Bearer token| devices
    devices -->|JSON device list| validate[Validate response]
    validate --> audit[Audit timestamps and expiry]
    audit --> report[Print counts and per-device flags]
```

The implementation lives in [`list_devices.py`](../list_devices.py). It uses
`requests` for HTTPS calls and `python-dotenv` to load `.env`.

## OAuth authentication

At startup, `load_dotenv()` loads credentials from `.env` without overriding
values already set in the process environment. The application reads
`TS_OAUTH_CLIENT_ID` and `TS_OAUTH_CLIENT_SECRET`. It stops with a clear error
if either value is missing.

`get_access_token()` sends a form-encoded `POST` to
`https://api.tailscale.com/api/v2/oauth/token` and reads the `access_token` from
the JSON response. The request has a 10-second timeout. `requests` raises for
an unsuccessful HTTP status; the application does not retry or cache tokens.

## Device API request and response

`list_devices()` sends a `GET` request to
`https://api.tailscale.com/api/v2/tailnet/-/devices`, with the token in the
`Authorization: Bearer` header. Tailscale interprets `-` as the tailnet
associated with the token. This request also has a 10-second timeout.

The response must be a JSON object with a `devices` array, and every array item
must be an object. Otherwise, the application raises a `ValueError`.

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

The API also returns metadata, including `machineKey` and `nodeKey`.
The audit ignores those fields and does not print them.

## Device processing and audit

The CLI accepts positive whole-number thresholds through `--stale-days` and
`--expiry-days`. Defaults are 90 and 30 days. `audit_devices()` captures the
current time in UTC and converts parsed timestamps to UTC before comparing
them.

For each device, the audit:

1. Uses `hostname`, falling back to `name`, then `id`, for its report label.
2. Parses `lastSeen` and flags the device when its timestamp falls on or before
   the stale cutoff (`now - stale_days`).
3. Checks `keyExpiryDisabled`. If true, it reports expiry as disabled. If the
   field is missing or not a boolean, it reports the expiry status as
   unavailable.
4. When `keyExpiryDisabled` is false, the audit parses `expires`. It flags an
   expired key separately from a key expiring within the configured window
   (`now + expiry_days`).
5. Keeps both stale and key-expiry flags when a device meets both conditions.

Missing timestamps appear as unknown or unavailable, not as stale or expiring.
Invalid timestamp formats and timestamps without a timezone raise an error
instead of producing a misleading audit result.

## Report

`print_report()` prints the device total and separate counts for stale devices,
keys expiring soon, and expired keys. It then prints one line per device with
its name, operating system, last-seen time, key-expiry status, and flags. An
empty API list produces a `No devices found.` message.

HTTP errors, missing credentials, malformed API responses, and invalid
timestamps stop the run with an error; the application does not emit a
success-shaped report after a failure.
