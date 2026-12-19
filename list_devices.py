from __future__ import annotations

import argparse
import os
from collections.abc import Mapping, Sequence
from dataclasses import dataclass
from datetime import datetime, timedelta, timezone

import requests
from dotenv import load_dotenv

BASE = "https://api.tailscale.com/api/v2"

load_dotenv()


def get_access_token() -> str:
    client_id = os.environ.get("TS_OAUTH_CLIENT_ID")
    client_secret = os.environ.get("TS_OAUTH_CLIENT_SECRET")
    if not client_id or not client_secret:
        raise ValueError(
            "Set TS_OAUTH_CLIENT_ID and TS_OAUTH_CLIENT_SECRET in .env or the environment."
        )

    resp = requests.post(
        f"{BASE}/oauth/token",
        data={
            "client_id": client_id,
            "client_secret": client_secret,
        },
        timeout=10,
    )
    resp.raise_for_status()
    return resp.json()["access_token"]


def list_devices(token: str) -> list[dict[str, object]]:
    # "-" means "the tailnet that owns this token"
    resp = requests.get(
        f"{BASE}/tailnet/-/devices",
        headers={"Authorization": f"Bearer {token}"},
        timeout=10,
    )
    resp.raise_for_status()
    payload = resp.json()
    if not isinstance(payload, dict) or not isinstance(payload.get("devices"), list):
        raise ValueError("The Tailscale API response must contain a devices list.")
    if not all(isinstance(device, dict) for device in payload["devices"]):
        raise ValueError("Every item in the Tailscale devices list must be an object.")
    return payload["devices"]


@dataclass(frozen=True)
class DeviceAudit:
    name: str
    operating_system: str
    last_seen: datetime | None
    key_expiry_status: str
    flags: tuple[str, ...]


def parse_timestamp(value: object, field: str, device_name: str) -> datetime | None:
    if value is None or value == "":
        return None
    if not isinstance(value, str):
        raise ValueError(f"{field} for {device_name!r} must be an ISO-8601 string.")

    try:
        parsed = datetime.fromisoformat(value.replace("Z", "+00:00"))
    except ValueError as exc:
        raise ValueError(
            f"{field} for {device_name!r} is not a valid ISO-8601 timestamp: {value!r}."
        ) from exc
    if parsed.utcoffset() is None:
        raise ValueError(f"{field} for {device_name!r} must include a timezone.")
    return parsed.astimezone(timezone.utc)


def _text_field(device: Mapping[str, object], field: str, default: str) -> str:
    value = device.get(field)
    if value is None or value == "":
        return default
    if not isinstance(value, str):
        raise ValueError(f"Device field {field!r} must be a string.")
    return value


def audit_devices(
    devices: Sequence[Mapping[str, object]],
    stale_days: int = 90,
    expiry_days: int = 30,
    now: datetime | None = None,
) -> list[DeviceAudit]:
    if stale_days <= 0 or expiry_days <= 0:
        raise ValueError("Stale and expiry thresholds must be positive numbers of days.")

    current_time = now or datetime.now(timezone.utc)
    if current_time.utcoffset() is None:
        raise ValueError("The audit time must include a timezone.")
    current_time = current_time.astimezone(timezone.utc)
    stale_cutoff = current_time - timedelta(days=stale_days)
    expiry_cutoff = current_time + timedelta(days=expiry_days)
    audits = []

    for device in devices:
        name = _text_field(device, "hostname", "")
        if not name:
            name = _text_field(device, "name", "")
        if not name:
            name = _text_field(device, "id", "unknown device")
        operating_system = _text_field(device, "os", "unknown OS")
        last_seen = parse_timestamp(device.get("lastSeen"), "lastSeen", name)
        flags = []

        if last_seen is not None and last_seen <= stale_cutoff:
            flags.append(f"not seen in {stale_days}+ days")

        expiry_disabled = device.get("keyExpiryDisabled")
        if expiry_disabled is True:
            key_expiry_status = "disabled"
        elif expiry_disabled is not False:
            key_expiry_status = "status unavailable"
        else:
            expires = parse_timestamp(device.get("expires"), "expires", name)
            if expires is None:
                key_expiry_status = "date unavailable"
            elif expires <= current_time:
                key_expiry_status = f"expired on {_format_timestamp(expires)}"
                flags.append("key expired")
            elif expires <= expiry_cutoff:
                key_expiry_status = (
                    f"expires within {expiry_days} days "
                    f"({_format_timestamp(expires)})"
                )
                flags.append(f"key expires within {expiry_days} days")
            else:
                key_expiry_status = f"expires {_format_timestamp(expires)}"

        audits.append(
            DeviceAudit(
                name=name,
                operating_system=operating_system,
                last_seen=last_seen,
                key_expiry_status=key_expiry_status,
                flags=tuple(flags),
            )
        )

    return audits


def _format_timestamp(value: datetime) -> str:
    return value.isoformat(timespec="seconds").replace("+00:00", "Z")


def print_report(
    audits: Sequence[DeviceAudit], stale_days: int, expiry_days: int
) -> None:
    stale_count = sum(
        any(flag.startswith("not seen in ") for flag in audit.flags) for audit in audits
    )
    expiring_count = sum(
        any(flag.startswith("key expires within ") for flag in audit.flags)
        for audit in audits
    )
    expired_count = sum("key expired" in audit.flags for audit in audits)

    print(
        f"Device audit: {len(audits)} devices; "
        f"{stale_count} stale; {expiring_count} expiring soon; {expired_count} expired."
    )
    print(f"Thresholds: not seen in {stale_days}+ days; key expiry within {expiry_days} days.")
    if not audits:
        print("No devices found.")
        return

    for audit in audits:
        last_seen = (
            _format_timestamp(audit.last_seen) if audit.last_seen is not None else "unknown"
        )
        flags = ", ".join(audit.flags) if audit.flags else "none"
        print(
            f"- {audit.name} ({audit.operating_system}); last seen: {last_seen}; "
            f"key: {audit.key_expiry_status}; flags: {flags}"
        )


def positive_days(value: str) -> int:
    try:
        days = int(value)
    except ValueError as exc:
        raise argparse.ArgumentTypeError("must be a positive whole number of days") from exc
    if days <= 0:
        raise argparse.ArgumentTypeError("must be a positive whole number of days")
    return days


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="Audit stale Tailscale devices and key expiry.")
    parser.add_argument(
        "--stale-days",
        type=positive_days,
        default=90,
        help="flag devices not seen in this many days (default: 90)",
    )
    parser.add_argument(
        "--expiry-days",
        type=positive_days,
        default=30,
        help="flag keys expiring within this many days (default: 30)",
    )
    args = parser.parse_args()

    devices = list_devices(get_access_token())
    report = audit_devices(devices, args.stale_days, args.expiry_days)
    print_report(report, args.stale_days, args.expiry_days)
