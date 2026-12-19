# Tailscale devices guide

This project lists the devices in the tailnet associated with a Tailscale OAuth
client. It calls the Tailscale API over HTTPS; Tailscale does not need to be
installed or running inside the development container. The container only
needs internet access.

## Set up the development container

Open this repository in VS Code and reopen it in the Dev Container. The
container uses Python 3.12 and installs the dependency in `requirements.txt`
when it is created.

## Configure credentials

Create a Tailscale OAuth client with permission to read devices in your
tailnet. Set its credentials in the environment before running the script:

```powershell
$env:TS_OAUTH_CLIENT_ID = "your-client-id"
$env:TS_OAUTH_CLIENT_SECRET = "your-client-secret"
python list_devices.py
```

On macOS or Linux, use `export` to set the two environment variables instead.
Do not commit credentials; `.env` files are ignored by Git.

The script requests an OAuth access token and prints each device's hostname,
operating system, and addresses.
