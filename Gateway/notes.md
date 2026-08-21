### Notes

- protect from DDOs attacks with:
limit_req_zone
(maybe not from diff country??)

- configure passive health checks (a cron basically)

## Gateway

This project can use NGINX as a reverse proxy in front of the frontend and backend.

The goal is:

- browser calls `http://localhost` or `http://localhost:80`
- NGINX forwards `/api/*` to the Go backend (`:8080`)
- NGINX forwards everything else to the Vite frontend (`:5173`) during development
- in production, NGINX can also serve the built frontend files directly

## 1) Install NGINX

On Ubuntu/Debian:

```bash
sudo apt update
sudo apt install nginx
```

## 2) Create a gateway config

cp /etc/nginx/conf.d/

- create a config file

<!-- per dire cazzo consiglia sto mongoloide -->
<!-- ```bash
sudo nano /etc/nginx/conf.d/civilization.conf
``` -->

Use this config:

```nginx
upstream frontend {
    server 127.0.0.1:5173;
}

upstream backend {
    server 127.0.0.1:8080;
}

server {
    listen 80;
    server_name localhost;

    location /api/ {
        proxy_pass http://backend;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    location / {
        proxy_pass http://frontend;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

This is the simplest version for local development.

## 3) Start the backend and frontend

Start Go backend:

```bash
cd /home/adam/Desktop/new/civilization/Backend
go run main.go
```

Start Vite frontend:

```bash
cd /home/adam/Desktop/new/civilization/Frontend
npm install
npm run dev -- --host 0.0.0.0
```

This usually starts on port `5173`.

## 4) Validate and reload NGINX

Test the config:

```bash
sudo nginx -t
```

If valid, reload:

```bash
sudo systemctl reload nginx
```

Then open:

```text
http://localhost/
```

The frontend should be served by NGINX, and API calls such as:

```text
http://localhost/api/users
```

should be proxied to the Go backend.

## 5) Production mode

For production, instead of proxying to Vite, build the frontend:

```bash
cd /home/adam/Desktop/new/civilization/Frontend
npm run build
```

Then serve the generated files from a folder such as:

```nginx
root /home/adam/Desktop/new/civilization/Frontend/dist;
index index.html;

location / {
    try_files $uri /index.html;
}
```

A production config might look like:

```nginx
server {
    listen 80;
    server_name localhost;

    root /home/adam/Desktop/new/civilization/Frontend/dist;
    index index.html;

    location /api/ {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    location / {
        try_files $uri /index.html;
    }
}
```

## 6) Security and hardening

- protect from DDoS attacks with rate limiting:

```nginx
limit_req_zone $binary_remote_addr zone=api:10m rate=10r/s;
```

Then apply it:

```nginx
location /api/ {
    limit_req zone=api burst=20 nodelay;
    proxy_pass http://backend;
}
```

- use `ssl` with Let's Encrypt in production
- set `server_tokens off;`
- add `client_max_body_size` if uploads are enabled
- configure health checks for upstream services with a monitoring script or an external system

## 7) Notes

The gateway should primarily be a network entrypoint and not contain game logic. The backend remains responsible for app logic and API responses, while NGINX only routes and protects traffic.

This keeps the architecture clean:

- NGINX: ingress / reverse proxy / TLS / rate limiting
- Backend: business logic and database access
- Frontend: browser rendering and UX

## 8) Useful commands

```bash
sudo nginx -t
sudo systemctl status nginx
sudo systemctl reload nginx
sudo journalctl -u nginx -f
```

If we want to support HTTPS later, we can add certificates and a second server block for port 443.
