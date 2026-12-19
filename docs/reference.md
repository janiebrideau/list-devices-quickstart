# API and configuration reference

This page describes the endpoints, credentials, command-line options, response
fields, and errors used by the device audit. See the
[setup guide](../README.md) to configure credentials or the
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

The application loads `.env` when Python imports `list_devices.py`. Existing
process environment values take precedence over values in the file.

| Variable | Required | Description |
| --- | --- | --- |
| `TS_OAUTH_CLIENT_ID` | Yes | OAuth client ID for the target tailnet. |
| `TS_OAUTH_CLIENT_SECRET` | Yes | Case-sensitive OAuth client secret. |

Place `.env` in the project root. If either variable is missing or empty, the
script raises `ValueError`. Git ignores `.env`; keep the values private. The
project declares `requests` and `python-dotenv` in `requirements.txt`.

## CLI arguments

Run the script with the default thresholds:

```powershell
python .\list_devices.py
```

| Argument | Type | Default | Behavior |
| --- | --- | --- | --- |
| `--stale-days` | Positive integer | `90` | Flag devices with `lastSeen` at or before `now - N days`. |
| `--expiry-days` | Positive integer | `30` | Flag keys expiring within `N` days; report past dates as expired. |

For example:

```powershell
python .\list_devices.py --stale-days 60 --expiry-days 14
```

Both arguments must be positive whole numbers. `argparse` rejects zero,
negative, or non-integer values before the API requests run.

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

The CLI lets request and validation errors stop the run; it does not retry or
print a report after an earlier failure.

- Missing credentials raise `ValueError`.
- Non-success HTTP statuses raise `requests.exceptions.HTTPError`.
- Network timeouts raise a Requests timeout exception. Both API requests use a
  10-second timeout.
- A response without a `devices` list, or with non-object list items, raises
  `ValueError`. Invalid JSON or a token response without `access_token` also
  stops processing.
- Invalid timestamps, timestamps without a timezone, and non-string display
  fields raise `ValueError`.
- Invalid CLI thresholds make `argparse` print an error and exit.

For HTTP 401, HTTP 403, timeout, and response-shape symptoms, follow the
[troubleshooting guide](troubleshooting.md).
