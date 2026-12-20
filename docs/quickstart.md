---
description: Set up the Python or Go Tailscale device audit and run a first report.
---

# Quickstart

This project includes matching Python and Go command-line tools for auditing
devices in the tailnet associated with a Tailscale OAuth client. Both call the
Tailscale API over HTTPS, flag stale devices and expiring keys, and print a
short report. The development container includes both language toolchains.

## Before you begin

- VS Code, Docker, and the Dev Containers extension.
- A Tailscale account and tailnet. Add at least one device to see a non-empty
  report.
- Permission to create an OAuth client and grant `devices:core:read`. If you
  lack access, ask a tailnet administrator.

## Set up the development container

Open this repository in VS Code and reopen it in the Dev Container. It installs
the Python dependencies from `python/requirements.txt` and provides Python 3.12
and Go 1.27. The container needs internet access to call the Tailscale API.

## Configure OAuth credentials

1. In the Tailscale admin console, open **Trust credentials** and choose
   **Credential**.
2. Select **OAuth**.
3. Under `devices:core`, select **Read**. This grants the
   `devices:core:read` scope that the device-list API requires.
4. Create the credential. On the **Credential created** page, copy the client
   ID and secret before you close the page. Tailscale displays the secret on
   that page; after you close it, you cannot retrieve it.

For details, see Tailscale's
[OAuth client guide](https://tailscale.com/docs/features/oauth-clients) and
[scope reference](https://tailscale.com/docs/reference/trust-credentials#scopes).

Copy `.env.example` to `.env` and replace the placeholders with the client ID
and secret:

=== "PowerShell"

    ```powershell
    Copy-Item .env.example .env
    ```

=== "macOS and Linux"

    ```sh
    cp .env.example .env
    ```

Both CLIs read `TS_OAUTH_CLIENT_ID` and `TS_OAUTH_CLIENT_SECRET` from the
process environment or `.env` in the repository root. Existing process
environment values take precedence. Do not commit credentials. Git excludes
`.env` from version control; `.env.example` contains placeholders.

For authentication, permissions, and API errors, see the
[troubleshooting guide](troubleshooting.md). The
[API and configuration reference](reference.md) lists endpoints, fields, and
command-line options.

## Run your first audit

### Python

Install dependencies and run the script from the repository root:

```sh
python -m pip install -r python/requirements.txt
python python/list_devices.py
```

### Go

Run the Go CLI from its module directory:

```sh
cd go
go run .
```

Both tools default to flagging devices not seen in 90 or more days and keys
expiring within 30 days. Use `--stale-days` and `--expiry-days` to change those
positive whole-number windows. Both implementations request a fresh OAuth
access token at the start of each run. See the
[Audit stale devices guide](audit-stale-devices.md) for a sample report and
step-by-step interpretation.

For API fields and response handling, see the [Reference](reference.md).

## Test the implementations

Run the Python unit tests from the repository root:

```sh
python -m unittest discover -s python/tests -t python -v
```

Run the Go tests from the Go module directory:

```sh
cd go
go test ./...
```

The Tests workflow runs both suites on pushes and pull requests. The Docs
quality workflow checks Markdown formatting with markdownlint-cli2, links with
Lychee, and prose with Vale and the write-good rules. Use the repository's
Actions tab to run either workflow manually.
