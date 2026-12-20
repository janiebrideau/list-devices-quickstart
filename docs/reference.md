# API and configuration reference

This page describes the endpoints, credentials, command-line options, response
fields, and errors used by the Python and Go device audits. See the
[setup guide](quickstart.md) to configure credentials or the
[troubleshooting guide](troubleshooting.md) for recovery steps.

## API endpoints

### Request an access token

- **Method:** `POST`
- **URL:** `https://api.tailscale.com/api/v2/oauth/token`
- **Form fields:** `client_id` and `client_secret`
- **Response field used:** `access_token`
- **Timeout:** 10 seconds

The application sends the OAuth client credentials as form data. It does not
send a separate `scope` parameter; the OAuth client's configured permissions
control the access granted to its token.

### List tailnet devices

- **Method:** `GET`
- **URL:** `https://api.tailscale.com/api/v2/tailnet/-/devices`
- **Authentication:** `Authorization: Bearer <access_token>`
- **Timeout:** 10 seconds

Tailscale treats `-` as the tailnet associated with the token. The response
must be a JSON object with a `devices` array. Every item in the array must be
an object.

## Authentication and permissions

Create a Tailscale OAuth client and configure read access to devices. The
current scope for this endpoint is `devices:core:read`. See Tailscale's
[OAuth client guide](https://tailscale.com/docs/features/oauth-clients) and
[scope reference](https://tailscale.com/docs/reference/trust-credentials#scopes).

Tailscale access tokens expire after one hour. The CLI requests a fresh token
at the start of each run; it does not cache or refresh a token.

## Environment variables

Both implementations load `.env` without overriding existing process
environment values. Python calls `load_dotenv()` as
`python/list_devices.py` loads; Go searches the current directory and its
parent directory.

| Variable | Required | Description |
| --- | --- | --- |
| `TS_OAUTH_CLIENT_ID` | Yes | OAuth client ID for the target tailnet. |
| `TS_OAUTH_CLIENT_SECRET` | Yes | Case-sensitive OAuth client secret. |

Place `.env` in the project root. If either variable is missing or empty, the
CLI stops with an error. Git ignores `.env`; keep the values private. Install
Python dependencies from `python/requirements.txt`; the Go module uses
`godotenv` in `go/go.mod`.

## CLI arguments

Run the Python script with the default thresholds from the repository root:

```powershell
python .\python\list_devices.py
```

| Argument | Type | Default | Behavior |
| --- | --- | --- | --- |
| `--stale-days` | Positive integer | `90` | Flag devices with `lastSeen` at or before `now - N days`. |
| `--expiry-days` | Positive integer | `30` | Flag keys expiring within `N` days; report past dates as expired. |

For example:

```powershell
python .\python\list_devices.py --stale-days 60 --expiry-days 14
```

The Go CLI accepts the same flags and defaults. Run it from its module
directory:

```powershell
Set-Location go
go run . --stale-days 60 --expiry-days 14
```

Both arguments must be positive whole numbers. Python's `argparse` and the Go
CLI reject invalid values before making API requests.

## Device response fields

A live device-list response inspected on 2026-12-19 had a top-level `devices`
array. The following fields are the ones the audit reads; the audit ignores
other API fields.

| Field | Expected value | Audit behavior |
| --- | --- | --- |
| `hostname` | String | Preferred report label. |
| `name` | String | Fallback report label when `hostname` is missing or empty. |
| `id` | String | Final report-label fallback; otherwise the label is `unknown device`. |
| `os` | String | Printed as the operating system; defaults to `unknown OS`. |
| `lastSeen` | Timezone-aware ISO 8601 string, or empty/null | The audit converts it to UTC. Missing values print as `unknown`; it flags values on or before the stale cutoff. |
| `keyExpiryDisabled` | Boolean | The report says `disabled` for `true`; for `false`, the audit checks `expires`. Missing or non-boolean values produce `status unavailable`. |
| `expires` | Timezone-aware ISO 8601 string, or empty/null | The audit reports missing values as `date unavailable`, past dates as expired, and dates within the expiry window as expiring soon. |

The live response included timezone-aware timestamp strings for `lastSeen` and
`expires`, and boolean values for `keyExpiryDisabled`. The API can return
fields such as `machineKey` and `nodeKey`; the audit does not use or print them.

## Error behavior

Both CLIs let request and validation errors stop the run; they do not retry or
print a report after an earlier failure.

- Missing credentials stop the run with a clear error.
- Python raises `requests.exceptions.HTTPError` for non-success HTTP statuses;
  Go reports the endpoint and HTTP status.
- Network timeouts stop the request. Both API requests use a 10-second timeout.
- A response without a `devices` array, or with non-object list items, stops
  processing. Invalid JSON or a token response without `access_token` also
  stops processing.
- Invalid timestamps and timestamps without a timezone stop processing.
  Python reports non-string display fields as `ValueError`; Go reports a JSON
  decoding error.
- The CLIs reject invalid thresholds before they make API requests.

For HTTP 401, HTTP 403, timeout, and response-shape symptoms, follow the
[troubleshooting guide](troubleshooting.md).
