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

The script requests an OAuth access token and prints each device's hostname,
operating system, and addresses.
