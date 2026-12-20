# Tailscale devices guide

This project provides Python and Go command-line tools for auditing stale
devices and expiring or expired keys in a Tailscale tailnet. Tailnet
administrators can use them to review device activity and key expiry.

Example report line (fake data):

```text
- laptop-demo (Linux); last seen: 2026-01-01T00:00:00Z; key: disabled; flags: not seen in 90+ days
```

- [Quickstart](quickstart.md): configure credentials and run either CLI.
- [Guides](audit-stale-devices.md): audit stale devices and keys.
- [Troubleshooting](troubleshooting.md): resolve common authentication, API,
  and network failures.
