import os

import requests
from dotenv import load_dotenv

BASE = "https://api.tailscale.com/api/v2"

load_dotenv()


def get_access_token() -> str:
    resp = requests.post(
        f"{BASE}/oauth/token",
        data={
            "client_id": os.environ["TS_OAUTH_CLIENT_ID"],
            "client_secret": os.environ["TS_OAUTH_CLIENT_SECRET"],
        },
        timeout=10,
    )
    resp.raise_for_status()
    return resp.json()["access_token"]


def list_devices(token: str) -> list[dict]:
    # "-" means "the tailnet that owns this token"
    resp = requests.get(
        f"{BASE}/tailnet/-/devices",
        headers={"Authorization": f"Bearer {token}"},
        timeout=10,
    )
    resp.raise_for_status()
    return resp.json()["devices"]


if __name__ == "__main__":
    for d in list_devices(get_access_token()):
        print(d.get("hostname"), d.get("os"), d.get("addresses"))
