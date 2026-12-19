# Tailscale devices guide

This project lists the devices in the tailnet associated with a Tailscale OAuth
client. It calls the Tailscale API over HTTPS; Tailscale does not need to be
installed or running inside the development container. The container only
needs internet access.

## Set up the development container

Open this repository in VS Code and reopen it in the Dev Container. The
container uses Python 3.12 and installs the dependencies in `requirements.txt`
when it is created.

## Configure credentials

Create a Tailscale OAuth client with permission to read devices in your
tailnet. Copy `.env.example` to `.env` and replace the placeholder values with
your client ID and client secret:

```powershell
Copy-Item .env.example .env
```

On macOS or Linux, use `cp .env.example .env`. The script loads the credentials
from `.env` when it runs. Alternatively, you can set `TS_OAUTH_CLIENT_ID` and
`TS_OAUTH_CLIENT_SECRET` directly in your environment.

Run the script:

```powershell
python .\list_devices.py
```

Do not commit credentials. `.env` is ignored by Git; `.env.example` contains
only placeholders and is safe to commit.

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
fields. A disabled key expiry is shown as such and is not reported as expiring;
missing timestamps are shown as unknown. Dates are interpreted as timezone-aware
ISO 8601 values.

A live, read-only response inspected on 2026-12-19 had a top-level `devices`
array containing two device objects. Both included `hostname`, `name`, `os`,
`lastSeen`, `expires`, and `keyExpiryDisabled`. The two date fields were
timezone-aware ISO 8601 strings; `keyExpiryDisabled` was `false` for both
devices. The response also contained fields such as `machineKey` and `nodeKey`;
the audit does not print those values or other unused fields.
