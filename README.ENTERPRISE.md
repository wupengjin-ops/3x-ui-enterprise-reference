
# 3x-ui Enterprise Version

## Features
- Docker one-click deployment
- Nginx reverse proxy
- Hidden admin panel path (/secure-panel/)
- Local binding only backend
- Production hardened structure

## Access
https://YOUR-IP/secure-panel/

## Security Notes
- Backend is NOT exposed publicly
- Only Nginx is exposed
- Panel path is hidden (not /panel or /admin)

## Deploy
docker compose up -d --build
