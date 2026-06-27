# VPS Deploy Check

This package was corrected for Docker VPS deployment:

- Fixed invalid Go import paths in `main.go` and `bootstrap/industrial_init.go`.
- Fresh installs bind the panel backend to `127.0.0.1:2053`.
- Fresh installs use hidden base path `/secure-panel/`.
- Docker Compose uses `network_mode: host` so Xray inbound ports opened in the panel can actually listen on the VPS.
- Nginx proxies `/secure-panel/` without stripping the prefix and supports WebSocket upgrade.

## Before starting

Put real certificate files here:

```text
ssl/fullchain.pem
ssl/privkey.pem
```

Or generate temporary self-signed certs:

```bash
bash scripts/generate_self_signed_ssl.sh
```

## Start

```bash
docker compose up -d --build
```

## Access

```text
https://YOUR_SERVER_IP/secure-panel/
https://YOUR_SERVER_IP/secure-panel/panel/socks
```

## Important

If you already have an existing `./data` database, the patched default settings will not override it. In that case set these in the panel settings or database:

- Web listen IP: `127.0.0.1`
- Base path: `/secure-panel/`
