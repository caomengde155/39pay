import hashlib
import hmac
import json
import time
import requests

BASE_URL = "https://api.39pay.com"
MCH_ID = "M001"
MCH_SECRET = "your_secret_here"

def sign(secret, timestamp, body):
    return hmac.new(
        secret.encode(),
        (timestamp + body).encode(),
        hashlib.sha256
    ).hexdigest()

def create_payment():
    body = json.dumps({
        "mch_id": MCH_ID,
        "amount": "1000",
        "currency": "USD",
        "order_id": "order_001",
        "notify_url": "https://your-site.com/callback"
    })

    timestamp = str(int(time.time()))
    nonce = "a1b2c3d4e5"
    signature = sign(MCH_SECRET, timestamp, body)

    resp = requests.post(
        f"{BASE_URL}/api/v1/pay",
        data=body,
        headers={
            "Content-Type": "application/json",
            "X-Timestamp": timestamp,
            "X-Nonce": nonce,
            "X-Signature": signature
        }
    )
    print(f"Status: {resp.status_code}")
    print(f"Response: {resp.json()}")

if __name__ == "__main__":
    create_payment()
