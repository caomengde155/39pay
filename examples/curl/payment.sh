#!/bin/bash

BASE_URL="https://api.39pay.com"
MCH_ID="M001"
MCH_SECRET="your_secret_here"

TIMESTAMP=$(date +%s)
NONCE="a1b2c3d4e5"
BODY='{"mch_id":"M001","amount":"1000","currency":"USD","order_id":"order_001","notify_url":"https://your-site.com/callback"}'

SIGNATURE=$(echo -n "${TIMESTAMP}${BODY}" | openssl dgst -sha256 -hmac "${MCH_SECRET}" | sed 's/^.* //')

curl -X POST "${BASE_URL}/api/v1/pay" \
  -H "Content-Type: application/json" \
  -H "X-Timestamp: ${TIMESTAMP}" \
  -H "X-Nonce: ${NONCE}" \
  -H "X-Signature: ${SIGNATURE}" \
  -d "${BODY}"
