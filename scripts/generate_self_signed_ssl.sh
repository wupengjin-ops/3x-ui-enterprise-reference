#!/usr/bin/env bash
set -euo pipefail
mkdir -p ssl
if [ -f ssl/fullchain.pem ] && [ -f ssl/privkey.pem ]; then
  echo "ssl/fullchain.pem and ssl/privkey.pem already exist"
  exit 0
fi
openssl req -x509 -nodes -newkey rsa:2048 -days 3650 \
  -keyout ssl/privkey.pem \
  -out ssl/fullchain.pem \
  -subj "/CN=3x-ui-enterprise-local"
chmod 600 ssl/privkey.pem
chmod 644 ssl/fullchain.pem
echo "Self-signed certificate generated in ./ssl"
