# Tailscale devices guide

This project lists devices in the tailnet associated with a Tailscale OAuth
client. The script calls the Tailscale API over HTTPS. You can run it in the
development container without installing or running Tailscale there. The
container needs internet access.

## Set up the development container

Open this repository in VS Code and reopen it in the Dev Container. The
container uses Python 3.12 and installs dependencies from `requirements.txt`
during creation.

## Configure credentials

Create a Tailscale OAuth client with permission to read devices in your
tailnet. Copy `.env.example` to `.env` and replace the placeholder values with
your client ID and client secret:

```powershell
Copy-Item .env.example .env
```

On macOS or Linux, use `cp .env.example .env`. The script reads credentials
from `.env`. Or set `TS_OAUTH_CLIENT_ID` and `TS_OAUTH_CLIENT_SECRET` directly
in your environment.

For authentication, permission, and API errors, see the
[troubleshooting guide](docs/troubleshooting.md).
The [API and configuration reference](docs/reference.md) lists endpoints,
permissions, fields, and command-line options.

Run the script:

```powershell
python .\list_devices.py
```

Do not commit credentials. Git excludes `.env` from version control. The
`.env.example` file contains placeholders, not credentials, so you can commit it.

The script requests an OAuth access token and prints a device audit. By
default, it flags devices not seen in 90 or more days and keys expiring within
30 days. Change either window when running it:

```powershell
python .\list_devices.py --stale-days 60 --expiry-days 14
```

The list-devices response is an object with a `devices` array. The audit reads
`hostname` (falling back to `name` or `id`), `os`, `lastSeen`, `keyExpiryDisabled`,
and `expires`. Tailscale's [published client schema](https://github.com/tailscale/tailscale/blob/main/client/tailscale/devices.go)
lists `lastSeen`, `keyExpiryDisabled`, and `expires` among its default device
fields. The audit reports disabled key expiry without flagging it as expiring.
It marks missing timestamps as `unknown` and interprets dates as timezone-aware
ISO 8601 values.

A live `GET` request to the device-list API on 2026-12-19 returned a top-level
`devices` array with two objects. Both objects included `hostname`, `name`, `os`, `lastSeen`,
`expires`, and `keyExpiryDisabled`. The date fields used timezone-aware ISO 8601
strings, and `keyExpiryDisabled` was `false` for both devices. The API also
returned fields such as `machineKey` and `nodeKey`; the report omits those keys
and other unused data.

## Documentation checks

The Docs quality workflow runs on every push and pull request. It checks
Markdown formatting with markdownlint-cli2, links with Lychee, and prose in
Markdown files with Vale and the write-good rules. You can also run it manually
from the repository's Actions tab.
