import unittest
from contextlib import redirect_stdout
from datetime import datetime, timezone
from io import StringIO

from list_devices import audit_devices, parse_timestamp, print_report


class AuditDevicesTests(unittest.TestCase):
    def test_flags_stale_device_and_key_at_thresholds(self):
        now = datetime(2025, 4, 1, tzinfo=timezone.utc)
        devices = [
            {
                "hostname": "stale.example.ts.net",
                "os": "linux",
                "lastSeen": "2025-01-01T00:00:00Z",
                "keyExpiryDisabled": False,
                "expires": "2025-05-01T00:00:00Z",
            }
        ]

        [audit] = audit_devices(devices, stale_days=90, expiry_days=30, now=now)

        self.assertEqual(
            audit.flags,
            ("not seen in 90+ days", "key expires within 30 days"),
        )
        self.assertEqual(
            audit.key_expiry_status,
            "expires within 30 days (2025-05-01T00:00:00Z)",
        )

        output = StringIO()
        with redirect_stdout(output):
            print_report([audit], stale_days=90, expiry_days=30)
        report = output.getvalue()
        self.assertIn("1 stale; 1 expiring soon; 0 expired", report)
        self.assertIn(
            "flags: not seen in 90+ days, key expires within 30 days",
            report,
        )

    def test_disabled_key_expiry_is_not_reported_as_expiring(self):
        now = datetime(2025, 4, 1, tzinfo=timezone.utc)
        devices = [
            {
                "hostname": "managed.example.ts.net",
                "lastSeen": "2025-03-31T00:00:00Z",
                "keyExpiryDisabled": True,
                "expires": "2020-01-01T00:00:00Z",
            }
        ]

        [audit] = audit_devices(devices, now=now)

        self.assertEqual(audit.key_expiry_status, "disabled")
        self.assertEqual(audit.flags, ())

    def test_expired_key_is_reported_separately_from_upcoming_expiry(self):
        now = datetime(2025, 4, 1, tzinfo=timezone.utc)
        devices = [
            {
                "hostname": "expired.example.ts.net",
                "keyExpiryDisabled": False,
                "expires": "2025-03-31T23:59:59Z",
            }
        ]

        [audit] = audit_devices(devices, now=now)

        self.assertEqual(audit.key_expiry_status, "expired on 2025-03-31T23:59:59Z")
        self.assertEqual(audit.flags, ("key expired",))

    def test_timestamp_requires_timezone(self):
        with self.assertRaisesRegex(ValueError, "must include a timezone"):
            parse_timestamp("2025-04-01T00:00:00", "lastSeen", "device")


if __name__ == "__main__":
    unittest.main()
