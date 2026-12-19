# Troubleshooting

This guide covers common authentication, API, and network failures from
[`list_devices.py`](../list_devices.py). The script lets Python show a traceback
when a request or data check fails. It does not retry failed requests or print
an audit report after an earlier failure.

## Missing environment variables

**Symptoms:** The script exits with `ValueError` and says to set
`TS_OAUTH_CLIENT_ID` and `TS_OAUTH_CLIENT_SECRET`.

**Cause:** One or both values are missing or empty. The script loads `.env` when
Python imports the module, then reads these exact variable names.

**Resolution:** Add both values to `.env` in the project root:

```text
TS_OAUTH_CLIENT_ID=your-client-id
TS_OAUTH_CLIENT_SECRET=your-client-secret
```

You can set both variables in your shell instead. Do not add quotes around
placeholder text, and do not commit real credentials. Git ignores `.env`; see
the [setup guide](../README.md) for credential setup.

## Invalid OAuth credentials

**Symptoms:** The request to the OAuth token endpoint fails with an
`HTTPError`, often with status 401, or the response does not contain an
`access_token`.

**Cause:** The client ID or secret may contain a typo, belong to another
credential, or refer to a revoked client. Tailscale client secrets are
case-sensitive.

**Resolution:** Copy the client ID and secret from the same active OAuth client.
Check for accidental whitespace. If you lost the secret or Tailscale revoked
the client, create a replacement OAuth client and update `.env`.
Never share the secret or access token when asking for help.

## HTTP 401: unauthorized

**Symptoms:** The device-list request fails with `requests.exceptions.HTTPError`
and status 401.

**Cause:** Tailscale did not accept the bearer token. The token may be invalid,
expired, or absent from the request.

**Resolution:** Run the script again so it requests a fresh token. The
application sends the token in an `Authorization: Bearer` header. Tailscale
access tokens expire after one hour; this CLI obtains a new token at the start
of each run. If the failure occurs at the token endpoint instead, follow
[Invalid OAuth credentials](#invalid-oauth-credentials).

## HTTP 403: forbidden or insufficient permissions

**Symptoms:** The device-list request fails with `requests.exceptions.HTTPError`
and status 403.

**Cause:** The token is valid, but the OAuth client lacks permission to read
devices in the target tailnet.

**Resolution:** Give the client read access to devices. Tailscale's current
scope for read access to the device-list endpoint is `devices:core:read`; in
the admin console, select the Devices: Core read permission. Check that the
credential belongs to the intended tailnet. See Tailscale's
[OAuth client guide](https://tailscale.com/docs/features/oauth-clients) and
[scope reference](https://tailscale.com/docs/reference/trust-credentials#scopes).

## Network timeout

**Symptoms:** Python reports a `requests.exceptions.Timeout` or
`requests.exceptions.ReadTimeout` while calling the OAuth or device endpoint.

**Cause:** The script could not complete the HTTPS request within the Requests
timeout. A proxy, firewall, DNS issue, or temporary connectivity problem may
block access to `api.tailscale.com`.

**Resolution:** Confirm that the machine has internet access and can make HTTPS
connections to `api.tailscale.com` on port 443. Review proxy and firewall
settings, then run the script again. The application uses a 10-second timeout
and does not retry automatically.

## Unexpected API response

**Symptoms:** The script raises `ValueError` saying the response must contain a
`devices` list, or that each device must be an object. A non-JSON response can
also cause a JSON decoding error.

**Cause:** The API returned a response with an unexpected structure, a proxy
returned an HTML error page, or the response format changed.

**Resolution:** Check which endpoint failed and inspect its HTTP status and
content type. Confirm that the script calls
`/api/v2/tailnet/-/devices` and that no proxy rewrites the response. Do not
share a raw device response: it can contain device identifiers and key
metadata.

If a device has a missing or empty `lastSeen` or `expires` value, the audit
shows the corresponding date as unknown or unavailable instead of treating it
as stale or expiring. Invalid timestamps, timestamps without a timezone, and
non-string values in fields such as `hostname` or `os` raise `ValueError`.
