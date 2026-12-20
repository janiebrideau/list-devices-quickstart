# Audit stale devices

This repository implements the same Tailscale device audit in Python and Go.
Both versions use the same credentials, API endpoints, default thresholds,
date rules, and report format. Choose either CLI; you do not need a local
Tailscale client.

## Shared behavior

| Area | Behavior |
| --- | --- |
| Authentication | OAuth client credentials from `TS_OAUTH_CLIENT_ID` and `TS_OAUTH_CLIENT_SECRET`; request a fresh token for each run. |
| Device API | `GET /api/v2/tailnet/-/devices` with a bearer token. |
| Timeout | 10 seconds per HTTP request; no automatic retries. |
| Thresholds | `--stale-days` defaults to 90; `--expiry-days` defaults to 30. Both must be positive whole numbers. |
| Audit | Flag stale devices, expiring keys, and expired keys; report key-expiry-disabled and unavailable states separately. |
| Data handling | Parse timezone-aware ISO 8601 timestamps and compare in UTC. Ignore sensitive API fields not needed by the report. |

## Differences

| Concern | Python | Go |
| --- | --- | --- |
| Source | [`python/list_devices.py`](https://github.com/janiebrideau/list-devices-quickstart/blob/main/python/list_devices.py) | [`go/main.go`](https://github.com/janiebrideau/list-devices-quickstart/blob/main/go/main.go) |
| Runtime | Python 3.12 or newer supported by the environment | Go 1.27 or newer |
| HTTP and JSON | `requests` and Python dictionaries | Standard `net/http` and typed structs with `encoding/json` |
| `.env` loading | Python calls `load_dotenv()` when it imports `python/list_devices.py` | `godotenv` searches the current directory and its parent |
| Dependencies | Install with `python -m pip install -r python/requirements.txt` | Go resolves the `godotenv` module from `go/go.mod` |
| Errors | Python exceptions and traceback | Concise error written to standard error |
| Tests | `unittest` | Go's standard `testing` package and `httptest` |

## Run and test

Run Python from the repository root:

```powershell
python .\python\list_devices.py --stale-days 60 --expiry-days 14
python -m unittest discover -s python/tests -t python -v
```

Run Go from its module directory:

```powershell
Set-Location go
go run . --stale-days 60 --expiry-days 14
go test ./...
```

The API response includes fields beyond those required for the audit. Both
implementations select the report fields and do not print `machineKey`,
`nodeKey`, or other unused metadata.
