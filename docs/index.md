---
description: Python and Go tools for Tailscale administrators who audit device activity and key expiry.
---

# Tailscale devices guide

This project provides Python and Go command-line tools for auditing stale
devices and expiring or expired keys in a Tailscale tailnet. Administrators
can use these tools to review device activity and key expiry.

**tailnet:** A private network managed through Tailscale.

**OAuth client:** A client ID and secret that let an application request
scoped API tokens.

Example report line (fake data):

```text
- laptop-demo (Linux); last seen: 2026-12-19T10:00:00Z; key: expires within 30 days (2026-12-30T00:00:00Z); flags: key expires within 30 days
```

- [Quickstart](quickstart.md): configure credentials and run either CLI.
- [Guides](audit-stale-devices.md): audit stale devices and keys.
- [Troubleshooting](troubleshooting.md): resolve common authentication, API,
  and network failures.
