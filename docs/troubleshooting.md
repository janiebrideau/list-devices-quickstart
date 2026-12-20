---
description: Diagnose OAuth, API response, and network errors in the Tailscale device audit CLIs.
---

# Troubleshooting

This guide covers common authentication, API, and network failures in the
[Python](https://github.com/janiebrideau/list-devices-quickstart/blob/main/python/list_devices.py)
and [Go](https://github.com/janiebrideau/list-devices-quickstart/blob/main/go/main.go)
CLIs. Python shows a traceback when a request or data check fails; Go prints an error to standard
error. Neither implementation retries failed requests or prints an audit
report after an earlier failure.

## Missing environment variables

**Symptoms:** Python exits with `ValueError`, or Go prints an error, saying to
set `TS_OAUTH_CLIENT_ID` and `TS_OAUTH_CLIENT_SECRET`.

**Cause:** One or both values are missing or empty. Python calls
`load_dotenv()` as it loads the module; Go searches the current directory and
its parent. Both then read these exact variable names.

**Resolution:** Add both values to `.env` in the project root:

```text
TS_OAUTH_CLIENT_ID=your-client-id
TS_OAUTH_CLIENT_SECRET=your-client-secret
```

You can set both variables in your shell instead. Do not add quotes around
placeholder text, and do not commit real credentials. Git ignores `.env`; see
the [setup guide](quickstart.md) for credential setup.

## Invalid OAuth credentials

**Symptoms:** The OAuth token request fails with HTTP 401, or the response
does not contain an `access_token`. Python raises an `HTTPError`; Go prints the
HTTP status or a response decoding error.

**Cause:** The client ID or secret may contain a typo, belong to another
credential, or refer to a revoked client. Tailscale client secrets are
case-sensitive.

**Resolution:** Copy the client ID and secret from the same active OAuth client.
Check for accidental whitespace. If you lost the secret or Tailscale revoked
the client, create a replacement OAuth client and update `.env`.
Never share the secret or access token when asking for help.

## HTTP 401: unauthorized

**Symptoms:** The device-list request fails with HTTP 401. Python raises
`requests.exceptions.HTTPError`; Go reports `device list request returned
HTTP 401`.

**Cause:** Tailscale did not accept the bearer token. The token may be invalid,
expired, or absent from the request.

**Resolution:** Run the script again so it requests a fresh token. The
application sends the token in an `Authorization: Bearer` header. Tailscale
access tokens expire after one hour; this CLI obtains a new token at the start
of each run. If the failure occurs at the token endpoint instead, follow
[Invalid OAuth credentials](#invalid-oauth-credentials).

## HTTP 403: forbidden or insufficient permissions

**Symptoms:** The device-list request fails with HTTP 403. Python raises
`requests.exceptions.HTTPError`; Go reports `device list request returned
HTTP 403`.

**Cause:** The token is valid, but the OAuth client lacks permission to read
devices in the target tailnet.

**Resolution:** Give the client read access to devices. Tailscale's current
scope for read access to the device-list endpoint is `devices:core:read`; in
the admin console, select the Devices: Core read permission. Check that the
credential belongs to the intended tailnet. See Tailscale's
[OAuth client guide](https://tailscale.com/docs/features/oauth-clients) and
[scope reference](https://tailscale.com/docs/reference/trust-credentials#scopes).

## Network timeout

**Symptoms:** The OAuth or device request exceeds its timeout. Python reports a
Requests timeout exception; Go reports an HTTP client timeout.

**Cause:** The CLI could not complete the HTTPS request within its 10-second
timeout. A proxy, firewall, DNS issue, or temporary connectivity problem may
block access to `api.tailscale.com`.

**Resolution:** Confirm that the machine has internet access and can make HTTPS
connections to `api.tailscale.com` on port 443. Review proxy and firewall
settings, then run the script again. The application uses a 10-second timeout
and does not retry automatically.

## Unexpected API response

**Symptoms:** The CLI reports that the response must contain a `devices`
array, or that each device must be an object. A non-JSON response can also
cause a JSON decoding error.

**Cause:** The API returned a response with an unexpected structure, a proxy
returned an HTML error page, or the response format changed.

**Resolution:** Check which endpoint failed and inspect its HTTP status and
content type. Confirm that the script calls
`/api/v2/tailnet/-/devices` and that no proxy rewrites the response. Do not
share a raw device response: it can contain device identifiers and key
metadata.

If a device has a missing or empty `lastSeen` or `expires` value, the audit
shows the corresponding date as unknown or unavailable instead of treating it
as stale or expiring. Invalid timestamps or timestamps without a timezone stop
the run. Python reports non-string values in fields such as `hostname` or `os`
as `ValueError`; Go reports a JSON decoding error.
