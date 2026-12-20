# Tailscale devices guide

This project includes matching Python and Go command-line tools for auditing
devices in the tailnet associated with a Tailscale OAuth client. Both call the
Tailscale API over HTTPS, flag stale devices and expiring keys, and print a
short report. The development container includes both language toolchains.

## Set up the development container

Open this repository in VS Code and reopen it in the Dev Container. It installs
the Python dependencies from `python/requirements.txt` and provides Go 1.27.
The container needs internet access to call the Tailscale API.

## Configure credentials

Create a Tailscale OAuth client with permission to read devices in your
tailnet. Copy `.env.example` to `.env` and replace the placeholders with your
client ID and client secret:

```powershell
Copy-Item .env.example .env
```

On macOS or Linux, use `cp .env.example .env`. Both implementations read
`TS_OAUTH_CLIENT_ID` and `TS_OAUTH_CLIENT_SECRET` from the process environment
or `.env` in the repository root. Existing process environment values take
precedence. For authentication, permissions, and API errors, see the
[troubleshooting guide](troubleshooting.md). The
[API and configuration reference](reference.md) lists endpoints,
permissions, fields, and command-line options.

Do not commit credentials. Git excludes `.env` from version control. The
`.env.example` file contains placeholders, not credentials, so you can commit it.

## Run the audit

### Python

Install dependencies and run the script from the repository root:

```powershell
python -m pip install -r python/requirements.txt
python .\python\list_devices.py
```

### Go

Run the Go CLI from its module directory:

```powershell
Set-Location go
go run . --stale-days 60 --expiry-days 14
```

Both tools default to flagging devices not seen in 90 or more days and keys
expiring within 30 days. Use `--stale-days` and `--expiry-days` to change those
positive whole-number windows. Both implementations request a fresh OAuth
access token at the start of each run.

The list-devices response is an object with a `devices` array. The audit reads
`hostname` (falling back to `name` or `id`), `os`, `lastSeen`,
`keyExpiryDisabled`, and `expires`. Tailscale's
[published client schema](https://github.com/tailscale/tailscale/blob/main/client/tailscale/devices.go)
lists `lastSeen`, `keyExpiryDisabled`, and `expires` among its default device
fields. The audit reports disabled key expiry without flagging it as expiring.
It marks missing timestamps as unknown and interprets dates as timezone-aware
ISO 8601 values.

A live `GET` request to the device-list API on 2026-12-19 returned a top-level
`devices` array with two objects. Both objects included `hostname`, `name`,
`os`, `lastSeen`, `expires`, and `keyExpiryDisabled`. The date fields used
timezone-aware ISO 8601 strings, and `keyExpiryDisabled` was `false` for both
devices. The API also returned fields such as `machineKey` and `nodeKey`; both
reports omit those keys and other unused data.

## Test the implementations

Run the Python unit tests from the repository root:

```powershell
python -m unittest discover -s python/tests -t python -v
```

Run the Go tests from the Go module directory:

```powershell
Set-Location go
go test ./...
```

The Tests workflow runs both suites on pushes and pull requests. The Docs
quality workflow checks Markdown formatting with markdownlint-cli2, links with
Lychee, and prose with Vale and the write-good rules. Use the repository's
Actions tab to run either workflow manually.

TODO: Confirm repository settings use GitHub Actions as the GitHub Pages
publishing source.
