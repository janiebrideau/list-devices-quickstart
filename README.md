# Tailscale devices guide

This project includes matching Python and Go command-line tools for auditing
devices in the tailnet associated with a Tailscale OAuth client. Both call the
Tailscale API over HTTPS, flag stale devices and expiring keys, and print a
short report. The development container includes both language toolchains.

See the [project documentation](docs/index.md) for the project guide.

## How to preview locally

Install the pinned documentation dependencies and start the local server:

```sh
python -m pip install -r requirements-docs.txt
mkdocs serve
```

Open the local URL printed by MkDocs in your browser.
