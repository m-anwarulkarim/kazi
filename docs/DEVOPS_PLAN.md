# KAZI SuperApp — DevOps & Deployment Plan (সম্পূর্ণ ইনফ্রাস্ট্রাকচার)

**Docker + GitHub Actions CI/CD + VPS + Cloudflare + Monitoring**

> এই ডকুমেন্টে KAZI SuperApp-এর সম্পূর্ণ DevOps আর্কিটেকচার — লোকাল ডেভেলপমেন্ট থেকে প্রোডাকশন ডিপ্লয়মেন্ট, CI/CD, মনিটরিং, ব্যাকআপ এবং স্কেলিং স্ট্র্যাটেজি।

---

## সূচিপত্র

1. [বর্তমান ইনফ্রাস্ট্রাকচার (যা আছে)](#1-বর্তমান)
2. [আর্কিটেকচার ওভারভিউ](#2-আর্কিটেকচার)
3. [এনভায়রনমেন্ট স্ট্র্যাটেজি](#3-এনভায়রনমেন্ট)
4. [VPS সার্ভার সেটআপ](#4-vps)
5. [ডোমেইন ও DNS (Cloudflare)](#5-ডোমেইন)
6. [SSL/TLS ও সিকিউরিটি](#6-ssl)
7. [Docker Production কনফিগারেশন](#7-docker-production)
8. [CI/CD Pipeline (GitHub Actions)](#8-cicd)
9. [Database ম্যানেজমেন্ট](#9-database)
10. [ব্যাকআপ ও ডিজাস্টার রিকভারি](#10-ব্যাকআপ)
11. [মনিটরিং ও অ্যালার্টিং](#11-মনিটরিং)
12. [লগিং](#12-লগিং)
13. [স্কেলিং স্ট্র্যাটেজি](#13-স্কেলিং)
14. [সিকিউরিটি হার্ডেনিং](#14-সিকিউরিটি)
15. [কস্ট এস্টিমেশন](#15-কস্ট)
16. [ফেজ রোলআউট](#16-রোলআউট)

---

## 1. বর্তমান ইনফ্রাস্ট্রাকচার (যা আছে) {#1-বর্তমান}

### ✅ যা তৈরি আছে

| কম্পোনেন্ট | ফাইল | অবস্থা |
|------------|------|--------|
| Docker Compose | `docker-compose.yml` | ✅ ৬ services (postgres, redis, backend, frontend, nginx, kong) |
| Backend Dockerfile | `docker/Dockerfile.backend` | ✅ Multi-stage, non-root user, 8000 port |
| Frontend Dockerfile | `docker/Dockerfile.frontend` | ✅ Multi-stage, non-root user, 3000 port |
| Nginx Config | `docker/nginx.conf` | ✅ Reverse proxy, gzip, WebSocket, security headers |
| Kong Gateway | `docker/kong.yml` | ✅ DB-less, rate limiting, CORS, correlation ID |
| SQL Migrations | `backend/migrations/` | ✅ ২৪ migrations, ৮৪ tables |
| Migrate CLI | `backend/cmd/migrate/` | ✅ up/down/steps/force |

### ❌ যা নেই (এই plan-এ তৈরি হবে)

- CI/CD pipeline (GitHub Actions)
- Production Docker Compose (secrets, health checks, restart policies)
- VPS provisioning guide
- Domain + Cloudflare setup
- SSL certificates
- Database backup strategy
- Monitoring & alerting
- Log aggregation
- Scaling strategy
- Security hardening

---

## 2. আর্কিটেকচার ওভারভিউ {#2-আর্কিটেকচার}

### Production Architecture

```
                        ┌──────────────────┐
                        │   Cloudflare     │
                        │   CDN + WAF      │
                        │   DNS + SSL      │
                        │   DDoS Protection│
                        └────────┬─────────┘
                                 │ HTTPS (443)
                                 ▼
                    ┌────────────────────────┐
                    │   VPS Server (Hetzner) │
                    │   Ubuntu 24.04 LTS     │
                    │   8 vCPU, 16GB RAM     │
                    │                        │
                    │  ┌──────────────────┐  │
                    │  │ Kong Gateway     │  │ ← Port 80 (internal)
                    │  │ Rate limit, CORS │  │
                    │  └────────┬─────────┘  │
                    │           │             │
                    │  ┌────────▼─────────┐  │
                    │  │ Nginx LB         │  │ ← Reverse proxy
                    │  │ gzip, headers    │  │
                    │  └───┬─────────┬────┘  │
                    │      │         │        │
                    │  ┌───▼───┐ ┌───▼───┐   │
                    │  │Frontend│ │Backend│   │
                    │  │SvelteKit│ │Go API│   │
                    │  │:3000  │ │:8000 │   │
                    │  └───────┘ └───┬───┘   │
                    │                │        │
                    │       ┌───────┴──────┐ │
                    │       │              │  │
                    │  ┌────▼────┐  ┌──────▼┐│
                    │  │PostgreSQL│  │ Redis ││
                    │  │PostGIS  │  │ Cache ││
                    │  │:5432    │  │ :6379 ││
                    │  └─────────┘  └───────┘│
                    │                        │
                    │  ┌──────────────────┐  │
                    │  │ Asynq Worker     │  │ ← Background jobs
                    │  │ (same Go binary) │  │
                    │  └──────────────────┘  │
                    └────────────────────────┘
                                │
                    ┌───────────┴───────────┐
                    │  Object Storage (S3)  │ ← Images, uploads
                    │  Cloudflare R2 / Minio│
                    └───────────────────────┘
```

### ট্র্যাফিক ফ্লো

```
User → Cloudflare (CDN + WAF + SSL)
     → VPS:443 (Cloudflare Tunnel / Proxy)
     → Kong (rate limit, auth, CORS)
     → Nginx (route: /api/* → backend, /* → frontend)
     → Backend (Go) / Frontend (SvelteKit Node)
     → PostgreSQL / Redis
```

---

## 3. এনভায়রনমেন্ট স্ট্র্যাটেজি {#3-এনভায়রনমেন্ট}

### ৩টি এনভায়রনমেন্ট

| এনভায়রনমেন্ট | উদ্দেশ্য | URL | সার্ভার |
|--------------|---------|-----|---------|
| **Development** | লোকাল ডেভেলপমেন্ট | `localhost` | Local Docker Compose |
| **Staging** | প্রি-প্রোডাকশন টেস্টিং | `staging.kazi.com.bd` | Same VPS (separate compose) |
| **Production** | লাইভ ইউজার | `kazi.com.bd` | Production VPS |

### Environment Variable Management

```
.env.example          ← Git-tracked template (no secrets)
.env                  ← Local dev (git-ignored)
.env.staging          ← Staging secrets (git-ignored)
.env.production       ← Production secrets (git-ignored)
```

### .env.example

```env
# ============================================================
# KAZI SuperApp — Environment Configuration
# ============================================================

# App
APP_NAME=kazi-superapp
APP_ENV=development                    # development | staging | production
APP_PORT=8000
CLIENT_URL=http://localhost

# Database (PostgreSQL + PostGIS)
DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=CHANGE_ME_IN_PRODUCTION
DB_NAME=kazi_db
DB_SSLMODE=disable                     # disable (dev) | require (prod)
DB_MAX_OPEN_CONNS=100
DB_MAX_IDLE_CONNS=25

# Redis
REDIS_HOST=redis:6379
REDIS_PASSWORD=
REDIS_DB=0

# JWT
JWT_ACCESS_SECRET=CHANGE_ME_32_CHARS_MINIMUM
JWT_REFRESH_SECRET=CHANGE_ME_ANOTHER_32_CHARS
JWT_ACCESS_EXPIRY=15m
JWT_REFRESH_EXPIRY=168h

# AI Provider
AI_PROVIDER=gemini                     # gemini | claude
GEMINI_API_KEY=
CLAUDE_API_KEY=

# File Storage
STORAGE_PROVIDER=local                 # local | s3 | r2
S3_BUCKET=
S3_REGION=
S3_ACCESS_KEY=
S3_SECRET_KEY=
S3_ENDPOINT=                           # For R2/Minio

# Third-Party Services
TWILIO_SID=
TWILIO_AUTH_TOKEN=
TWILIO_PHONE=
FCM_SERVER_KEY=
SMTP_HOST=
SMTP_PORT=587
SMTP_USER=
SMTP_PASSWORD=

# Payment Gateways
BKASH_APP_KEY=
BKASH_APP_SECRET=
SSLCOMMERZ_STORE_ID=
SSLCOMMERZ_STORE_PASS=

# Frontend
PUBLIC_API_URL=/api/v1
PUBLIC_WS_URL=ws://localhost/api/v1/ws
PUBLIC_DEFAULT_LOCALE=bn
```

---

## 4. VPS সার্ভার সেটআপ {#4-vps}

### রেকমেন্ডেড VPS

| প্রোভাইডার | প্ল্যান | স্পেসিফিকেশন | মাসিক খরচ |
|------------|---------|-------------|-----------|
| **Hetzner** (রেকমেন্ডেড) | CPX31 | 4 vCPU, 8GB RAM, 160GB NVMe | €13.49 (~$15) |
| **Hetzner** (স্কেল-আপ) | CPX41 | 8 vCPU, 16GB RAM, 240GB NVMe | €26.49 (~$29) |
| DigitalOcean | Premium | 4 vCPU, 8GB RAM, 160GB NVMe | $48 |
| Vultr | High Frequency | 4 vCPU, 8GB RAM, 128GB NVMe | $48 |

**Hetzner রেকমেন্ড করার কারণ:** সবচেয়ে সস্তা, EU/US datacenter, excellent performance।

### Phase 1 (Launch): Hetzner CPX31 — $15/month
### Phase 2 (Growth): Hetzner CPX41 — $29/month
### Phase 3 (Scale): Multiple servers + load balancer

### সার্ভার প্রভিশনিং স্ক্রিপ্ট

```bash
#!/bin/bash
# scripts/server-setup.sh — Run on fresh Ubuntu 24.04 VPS

set -euo pipefail

echo "=== KAZI SuperApp — Server Setup ==="

# 1. System update
apt update && apt upgrade -y

# 2. Essential packages
apt install -y \
  curl wget git htop ncdu ufw fail2ban \
  apt-transport-https ca-certificates gnupg lsb-release

# 3. Docker Engine
curl -fsSL https://get.docker.com | sh
systemctl enable docker
systemctl start docker

# 4. Docker Compose (plugin)
apt install -y docker-compose-plugin

# 5. Create app user (non-root)
useradd -m -s /bin/bash -G docker kazi
echo "kazi ALL=(ALL) NOPASSWD: ALL" >> /etc/sudoers.d/kazi

# 6. Firewall (UFW)
ufw default deny incoming
ufw default allow outgoing
ufw allow 22/tcp      # SSH
ufw allow 80/tcp      # HTTP
ufw allow 443/tcp     # HTTPS
ufw --force enable

# 7. Fail2ban (brute-force protection)
systemctl enable fail2ban
systemctl start fail2ban

# 8. SSH hardening
sed -i 's/#PermitRootLogin yes/PermitRootLogin no/' /etc/ssh/sshd_config
sed -i 's/#PasswordAuthentication yes/PasswordAuthentication no/' /etc/ssh/sshd_config
systemctl restart sshd

# 9. Swap (2GB — for 4GB RAM servers)
fallocate -l 2G /swapfile
chmod 600 /swapfile
mkswap /swapfile
swapon /swapfile
echo '/swapfile none swap sw 0 0' >> /etc/fstab

# 10. Create app directory
mkdir -p /opt/kazi
chown kazi:kazi /opt/kazi

# 11. Log rotation
cat > /etc/logrotate.d/kazi << 'EOF'
/opt/kazi/logs/*.log {
    daily
    rotate 14
    compress
    delaycompress
    missingok
    notifempty
}
EOF

echo "=== Server setup complete! ==="
echo "Login as: ssh kazi@<server-ip>"
echo "App dir: /opt/kazi"
```

---

## 5. ডোমেইন ও DNS (Cloudflare) {#5-ডোমেইন}

### ডোমেইন স্ট্রাকচার

| সাবডোমেইন | পয়েন্টস টু | ব্যবহার |
|-----------|-----------|---------|
| `kazi.com.bd` | VPS IP (Cloudflare proxied) | প্রোডাকশন ফ্রন্টেন্ড |
| `api.kazi.com.bd` | VPS IP (Cloudflare proxied) | প্রোডাকশন API (যদি আলাদা করা হয়) |
| `staging.kazi.com.bd` | VPS IP (Cloudflare proxied) | স্টেজিং |
| `admin.kazi.com.bd` | Same app, `/admin` route | অ্যাডমিন (optional, same app) |

### Cloudflare সেটআপ

```
1. Domain কিনো (Namecheap / Cloudflare Registrar)
2. Cloudflare-এ DNS add করো
3. A Record: kazi.com.bd → <VPS_IP> (Proxied ✅)
4. A Record: staging.kazi.com.bd → <VPS_IP> (Proxied ✅)
5. SSL/TLS → Full (Strict)
6. Page Rules / Cache Rules configure
```

### Cloudflare Settings

| সেটিং | ভ্যালু |
|--------|--------|
| SSL/TLS Mode | Full (Strict) |
| Always Use HTTPS | ✅ ON |
| Minimum TLS | 1.2 |
| Automatic HTTPS Rewrites | ✅ ON |
| HTTP/2 | ✅ ON |
| HTTP/3 (QUIC) | ✅ ON |
| Brotli | ✅ ON |
| Early Hints | ✅ ON |
| Rocket Loader | ❌ OFF (SvelteKit handles JS) |
| Auto Minify | CSS ✅, JS ❌, HTML ❌ |
| Browser Cache TTL | 4 hours |
| Security Level | Medium |
| Bot Fight Mode | ✅ ON |
| Under Attack Mode | Off (enable during attack) |

### Cloudflare Cache Rules

```
Rule 1: Static Assets — Cache Everything
  Match: URI Path matches /.*\.(js|css|png|jpg|jpeg|gif|ico|svg|woff2|webp|avif)
  Action: Cache Everything, Edge TTL 30 days, Browser TTL 1 year

Rule 2: API — Bypass Cache
  Match: URI Path starts with /api/
  Action: Bypass Cache

Rule 3: HTML Pages — Standard
  Match: URI Path does not match static assets
  Action: Standard, Edge TTL 1 hour
```

---

## 6. SSL/TLS ও সিকিউরিটি {#6-ssl}

### SSL Strategy: Cloudflare Origin Certificate

```
Client ←HTTPS→ Cloudflare ←HTTPS→ VPS (Origin Cert)
```

1. **Cloudflare → Client:** Cloudflare Universal SSL (ফ্রি, automatic)
2. **Cloudflare → VPS:** Cloudflare Origin Certificate (15 year, free)

### Origin Certificate Setup

```bash
# On VPS: /opt/kazi/ssl/
mkdir -p /opt/kazi/ssl

# Download origin cert from Cloudflare dashboard:
# SSL/TLS → Origin Server → Create Certificate
# Save as:
#   /opt/kazi/ssl/origin.pem      (certificate)
#   /opt/kazi/ssl/origin-key.pem  (private key)

chmod 600 /opt/kazi/ssl/origin-key.pem
```

### Kong HTTPS Config (Production)

```yaml
# docker/kong.production.yml — HTTPS termination at Kong
_format_version: "3.0"
_transform: true

services:
  - name: kazi-main
    url: http://nginx:80
    routes:
      - name: main-route
        paths: ["/"]
        protocols: ["https"]
    plugins:
      - name: rate-limiting
        config:
          minute: 300
          hour: 5000
          policy: local
      - name: cors
        config:
          origins: ["https://kazi.com.bd"]
          credentials: true
      - name: correlation-id
        config:
          header_name: X-Request-ID
          generator: uuid
          echo_downstream: true

  - name: kazi-auth
    url: http://nginx:80/api/v1/auth
    routes:
      - name: auth-route
        paths: ["/api/v1/auth"]
        protocols: ["https"]
    plugins:
      - name: rate-limiting
        config:
          minute: 10
          hour: 100
          policy: local

  - name: kazi-payment
    url: http://nginx:80/api/v1/payment
    routes:
      - name: payment-route
        paths: ["/api/v1/payment"]
        protocols: ["https"]
    plugins:
      - name: rate-limiting
        config:
          minute: 20
          hour: 200
          policy: local
```

---

## 7. Docker Production কনফিগারেশন {#7-docker-production}

### docker-compose.production.yml

```yaml
# docker-compose.production.yml
# Usage: docker compose -f docker-compose.yml -f docker-compose.production.yml up -d

services:
  postgres:
    environment:
      POSTGRES_PASSWORD: ${DB_PASSWORD}
    volumes:
      - pgdata:/var/lib/postgresql/data
      - /opt/kazi/backups/pg:/backups
    deploy:
      resources:
        limits:
          memory: 2G
          cpus: "2"
    logging:
      driver: "json-file"
      options:
        max-size: "50m"
        max-file: "5"

  redis:
    command: >
      redis-server
      --appendonly yes
      --maxmemory 512mb
      --maxmemory-policy allkeys-lru
      --requirepass ${REDIS_PASSWORD}
    deploy:
      resources:
        limits:
          memory: 512M
          cpus: "0.5"
    logging:
      driver: "json-file"
      options:
        max-size: "20m"
        max-file: "3"

  backend:
    image: ghcr.io/anwarul-karim/kazi-backend:${TAG:-latest}
    build:
      context: ./backend
      dockerfile: ../docker/Dockerfile.backend
    environment:
      APP_ENV: production
      DB_HOST: postgres
      DB_PORT: "5432"
      DB_SSLMODE: disable
      REDIS_HOST: redis:6379
      REDIS_PASSWORD: ${REDIS_PASSWORD}
    deploy:
      resources:
        limits:
          memory: 1G
          cpus: "2"
      replicas: 1
    logging:
      driver: "json-file"
      options:
        max-size: "50m"
        max-file: "5"

  # Background Worker (same Go binary, different entrypoint)
  worker:
    image: ghcr.io/anwarul-karim/kazi-backend:${TAG:-latest}
    command: ["./server", "--worker"]
    restart: unless-stopped
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy
    env_file:
      - .env.production
    environment:
      APP_ENV: production
      DB_HOST: postgres
      REDIS_HOST: redis:6379
    deploy:
      resources:
        limits:
          memory: 512M
          cpus: "1"
    networks:
      - kazi_net
    logging:
      driver: "json-file"
      options:
        max-size: "30m"
        max-file: "3"

  frontend:
    image: ghcr.io/anwarul-karim/kazi-frontend:${TAG:-latest}
    build:
      context: ./frontend
      dockerfile: ../docker/Dockerfile.frontend
    environment:
      PUBLIC_API_URL: /api/v1
      PUBLIC_WS_URL: wss://kazi.com.bd/api/v1/ws
      PUBLIC_DEFAULT_LOCALE: bn
    deploy:
      resources:
        limits:
          memory: 512M
          cpus: "1"
    logging:
      driver: "json-file"
      options:
        max-size: "30m"
        max-file: "3"

  nginx:
    volumes:
      - ./docker/nginx.production.conf:/etc/nginx/conf.d/default.conf:ro
      - /opt/kazi/ssl:/etc/nginx/ssl:ro
    deploy:
      resources:
        limits:
          memory: 128M
          cpus: "0.5"

  kong:
    environment:
      KONG_DECLARATIVE_CONFIG: /etc/kong/kong.yml
      KONG_PROXY_LISTEN: "0.0.0.0:8080 ssl, 0.0.0.0:8443 ssl http2"
      KONG_SSL_CERT: /etc/kong/ssl/origin.pem
      KONG_SSL_CERT_KEY: /etc/kong/ssl/origin-key.pem
    volumes:
      - ./docker/kong.production.yml:/etc/kong/kong.yml:ro
      - /opt/kazi/ssl:/etc/kong/ssl:ro
    ports:
      - "80:8080"
      - "443:8443"
    deploy:
      resources:
        limits:
          memory: 256M
          cpus: "0.5"
```

### Resource Budget (Hetzner CPX31: 4 vCPU, 8GB RAM)

```
Service         │ CPU  │ RAM    │ Notes
────────────────┼──────┼────────┼──────────────────────
PostgreSQL      │ 2.0  │ 2.0GB  │ Heaviest service
Redis           │ 0.5  │ 512MB  │ Cache + sessions
Backend (Go)    │ 2.0  │ 1.0GB  │ API server
Worker (Go)     │ 1.0  │ 512MB  │ Asynq background jobs
Frontend (Node) │ 1.0  │ 512MB  │ SSR server
Nginx           │ 0.5  │ 128MB  │ Reverse proxy
Kong            │ 0.5  │ 256MB  │ API gateway
OS + overhead   │ 0.5  │ 1.0GB  │ Ubuntu system
────────────────┼──────┼────────┼──────────────────────
Total           │ 8.0  │ ~6.0GB │ 2GB headroom ✅
```

---

## 8. CI/CD Pipeline (GitHub Actions) {#8-cicd}

### Pipeline Overview

```
Push to main ──→ GitHub Actions
                    │
         ┌──────────┼──────────┐
         ▼          ▼          ▼
      Lint/Test   Build      Security
      (Go test)   (Docker)   (Trivy scan)
         │          │          │
         └──────────┼──────────┘
                    ▼
              Push to GHCR
              (Container Registry)
                    │
                    ▼
         SSH Deploy to VPS
         (docker compose pull + up)
                    │
                    ▼
         Health Check ✅
         (curl /health)
```

### .github/workflows/deploy.yml

```yaml
name: Build & Deploy

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

env:
  REGISTRY: ghcr.io
  BACKEND_IMAGE: ghcr.io/${{ github.repository_owner }}/kazi-backend
  FRONTEND_IMAGE: ghcr.io/${{ github.repository_owner }}/kazi-frontend

jobs:
  # ─────────────────────────────────
  # Job 1: Test Backend
  # ─────────────────────────────────
  test-backend:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgis/postgis:16-3.4-alpine
        env:
          POSTGRES_USER: test
          POSTGRES_PASSWORD: test
          POSTGRES_DB: kazi_test
        ports: ["5432:5432"]
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
      redis:
        image: redis:7-alpine
        ports: ["6379:6379"]
        options: >-
          --health-cmd "redis-cli ping"
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
    steps:
      - uses: actions/checkout@v4

      - name: Set up Go
        uses: actions/setup-go@v5
        with:
          go-version: "1.27"
          cache-dependency-path: backend/go.sum

      - name: Run tests
        working-directory: backend
        env:
          DB_HOST: localhost
          DB_PORT: "5432"
          DB_USER: test
          DB_PASSWORD: test
          DB_NAME: kazi_test
          REDIS_HOST: localhost:6379
        run: |
          go test ./... -v -race -coverprofile=coverage.out
          go tool cover -func=coverage.out

      - name: Vet & lint
        working-directory: backend
        run: |
          go vet ./...

  # ─────────────────────────────────
  # Job 2: Test Frontend
  # ─────────────────────────────────
  test-frontend:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Set up Node
        uses: actions/setup-node@v4
        with:
          node-version: 22
          cache: npm
          cache-dependency-path: frontend/package-lock.json

      - name: Install & check
        working-directory: frontend
        run: |
          npm ci
          npm run check
          npm run build

  # ─────────────────────────────────
  # Job 3: Build & Push Docker Images
  # ─────────────────────────────────
  build:
    needs: [test-backend, test-frontend]
    if: github.event_name == 'push' && github.ref == 'refs/heads/main'
    runs-on: ubuntu-latest
    permissions:
      contents: read
      packages: write

    steps:
      - uses: actions/checkout@v4

      - name: Log in to GHCR
        uses: docker/login-action@v3
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}

      - name: Set up Docker Buildx
        uses: docker/setup-buildx-action@v3

      - name: Build & push backend
        uses: docker/build-push-action@v6
        with:
          context: ./backend
          file: docker/Dockerfile.backend
          push: true
          tags: |
            ${{ env.BACKEND_IMAGE }}:latest
            ${{ env.BACKEND_IMAGE }}:${{ github.sha }}
          cache-from: type=gha
          cache-to: type=gha,mode=max

      - name: Build & push frontend
        uses: docker/build-push-action@v6
        with:
          context: ./frontend
          file: docker/Dockerfile.frontend
          push: true
          tags: |
            ${{ env.FRONTEND_IMAGE }}:latest
            ${{ env.FRONTEND_IMAGE }}:${{ github.sha }}
          cache-from: type=gha
          cache-to: type=gha,mode=max

  # ─────────────────────────────────
  # Job 4: Deploy to VPS
  # ─────────────────────────────────
  deploy:
    needs: build
    runs-on: ubuntu-latest
    environment: production

    steps:
      - name: Deploy via SSH
        uses: appleboy/ssh-action@v1.2.0
        with:
          host: ${{ secrets.VPS_HOST }}
          username: kazi
          key: ${{ secrets.VPS_SSH_KEY }}
          script: |
            cd /opt/kazi

            # Pull latest images
            docker compose -f docker-compose.yml -f docker-compose.production.yml pull backend frontend

            # Run database migrations
            docker compose -f docker-compose.yml -f docker-compose.production.yml \
              run --rm backend ./server --migrate-up

            # Rolling restart (zero-downtime)
            docker compose -f docker-compose.yml -f docker-compose.production.yml \
              up -d --no-deps --build backend worker frontend

            # Cleanup old images
            docker image prune -f

            # Health check
            sleep 10
            curl -f http://localhost/health || exit 1

            echo "✅ Deployment successful!"
```

### GitHub Secrets Required

| Secret | বিবরণ |
|--------|--------|
| `VPS_HOST` | VPS IP address |
| `VPS_SSH_KEY` | SSH private key (kazi user) |
| `GHCR_TOKEN` | GitHub Container Registry token (auto via GITHUB_TOKEN) |

### Branch Strategy

```
main          ← Production deployments (auto-deploy)
staging       ← Staging deployments (auto-deploy to staging)
feature/*     ← Feature branches (PR → test only, no deploy)
hotfix/*      ← Urgent fixes (PR → main)
```

---

## 9. Database ম্যানেজমেন্ট {#9-database}

### Migration Strategy

```
Development:   GORM AutoMigrate (quick iteration)
Staging:       SQL migrations (cmd/migrate -direction up)
Production:    SQL migrations via CI/CD (automated)
```

### Production Migration Flow

```yaml
# In deploy job:
docker compose run --rm backend ./server --migrate-up
```

### Migration Safety Rules

1. **কখনো DROP TABLE না** — নতুন column add করো, পুরনো remove পরে
2. **সবসময় backward-compatible** — নতুন column-এ DEFAULT থাকবে
3. **বড় migration-এ lock avoid** — `CREATE INDEX CONCURRENTLY` ব্যবহার করো
4. **Rollback ready** — প্রতিটি `.up.sql`-এর সাথে `.down.sql` আছে

### Connection Pooling (Production)

```go
// PostgreSQL pool tuning for production
MaxOpenConns:     100
MaxIdleConns:     25
ConnMaxLifetime:  5 * time.Minute
ConnMaxIdleTime:  2 * time.Minute

// Redis pool tuning
PoolSize:         50
MinIdleConns:     10
MaxRetries:       3
```

---

## 10. ব্যাকআপ ও ডিজাস্টার রিকভারি {#10-ব্যাকআপ}

### PostgreSQL Backup Strategy

```bash
#!/bin/bash
# scripts/backup-db.sh — Daily automated backup

BACKUP_DIR="/opt/kazi/backups/pg"
DATE=$(date +%Y%m%d_%H%M%S)
FILENAME="kazi_db_${DATE}.sql.gz"
RETENTION_DAYS=30

mkdir -p "$BACKUP_DIR"

# Dump database (inside Docker)
docker exec kazi_postgres pg_dump \
  -U "${DB_USER}" \
  -d "${DB_NAME}" \
  --format=custom \
  --compress=9 \
  > "${BACKUP_DIR}/${FILENAME}"

# Upload to remote storage (Cloudflare R2 or S3)
# rclone copy "${BACKUP_DIR}/${FILENAME}" r2:kazi-backups/pg/

# Remove old local backups
find "$BACKUP_DIR" -name "kazi_db_*.sql.gz" -mtime +${RETENTION_DAYS} -delete

echo "✅ Backup complete: ${FILENAME}"
```

### Cron Schedule

```bash
# /etc/cron.d/kazi-backup
# Daily DB backup at 3 AM Bangladesh time (UTC+6 = 21:00 UTC)
0 21 * * * kazi /opt/kazi/scripts/backup-db.sh >> /opt/kazi/logs/backup.log 2>&1

# Weekly full system snapshot
0 3 * * 0 kazi /opt/kazi/scripts/backup-full.sh >> /opt/kazi/logs/backup.log 2>&1
```

### Redis Backup

```bash
# Redis AOF persistence is enabled (appendonly yes)
# Additional RDB snapshot backup:
docker exec kazi_redis redis-cli BGSAVE
cp /var/lib/docker/volumes/kazi_redisdata/_data/dump.rdb "${BACKUP_DIR}/redis_${DATE}.rdb"
```

### Disaster Recovery Plan

| সিনারিও | RTO | RPO | পদক্ষেপ |
|---------|-----|-----|---------|
| VPS Crash | 30 min | 24h | Hetzner snapshot → new server → restore DB backup |
| DB Corruption | 15 min | 1h | pg_restore from latest backup |
| Accidental Delete | 5 min | 0 | PostgreSQL PITR (WAL archiving) |
| Full DC Outage | 2h | 24h | Deploy to different region from backup |

---

## 11. মনিটরিং ও অ্যালার্টিং {#11-মনিটরিং}

### মনিটরিং স্ট্যাক (Lightweight)

```
┌──────────────────────────────────────────┐
│ Monitoring Stack (all Docker containers) │
├──────────────────────────────────────────┤
│                                          │
│  ┌──────────┐  ┌──────────┐             │
│  │ Prometheus│  │ Grafana  │             │
│  │ (metrics) │  │ (UI)     │             │
│  │ :9090    │  │ :3001    │             │
│  └────┬─────┘  └────┬─────┘             │
│       │              │                   │
│  ┌────▼──────────────▼────┐              │
│  │ Targets:               │              │
│  │ • Go backend /metrics  │              │
│  │ • Node exporter (OS)   │              │
│  │ • PostgreSQL exporter  │              │
│  │ • Redis exporter       │              │
│  │ • Nginx exporter       │              │
│  └────────────────────────┘              │
│                                          │
│  ┌──────────┐                            │
│  │ Loki     │  ← Log aggregation         │
│  │ (logs)   │                            │
│  │ :3100    │                            │
│  └──────────┘                            │
└──────────────────────────────────────────┘
```

### docker-compose.monitoring.yml

```yaml
services:
  prometheus:
    image: prom/prometheus:v3.1.0
    container_name: kazi_prometheus
    restart: unless-stopped
    volumes:
      - ./docker/prometheus.yml:/etc/prometheus/prometheus.yml:ro
      - promdata:/prometheus
    ports:
      - "127.0.0.1:9090:9090"
    networks:
      - kazi_net

  grafana:
    image: grafana/grafana:11.4.0
    container_name: kazi_grafana
    restart: unless-stopped
    environment:
      GF_SECURITY_ADMIN_PASSWORD: ${GRAFANA_PASSWORD:-admin}
      GF_SERVER_ROOT_URL: https://kazi.com.bd/grafana/
    volumes:
      - grafanadata:/var/lib/grafana
    ports:
      - "127.0.0.1:3001:3000"
    networks:
      - kazi_net

  loki:
    image: grafana/loki:3.3.2
    container_name: kazi_loki
    restart: unless-stopped
    volumes:
      - lokidata:/loki
    ports:
      - "127.0.0.1:3100:3100"
    networks:
      - kazi_net

  node-exporter:
    image: prom/node-exporter:v1.8.2
    container_name: kazi_node_exporter
    restart: unless-stopped
    pid: host
    volumes:
      - /proc:/host/proc:ro
      - /sys:/host/sys:ro
      - /:/rootfs:ro
    command:
      - '--path.procfs=/host/proc'
      - '--path.sysfs=/host/sys'
      - '--path.rootfs=/rootfs'
    networks:
      - kazi_net

volumes:
  promdata:
  grafanadata:
  lokidata:
```

### Go Backend Metrics (Prometheus)

```go
// internal/middleware/metrics.go
// Expose /metrics endpoint for Prometheus

import "github.com/prometheus/client_golang/prometheus/promhttp"

// Key metrics:
// - http_requests_total{method, path, status}
// - http_request_duration_seconds{method, path}
// - active_websocket_connections
// - orders_created_total{type}
// - ai_requests_total{feature, provider, cached}
// - db_query_duration_seconds{query}
```

### Grafana Dashboard Panels

| প্যানেল | মেট্রিক |
|---------|--------|
| Request Rate | `rate(http_requests_total[5m])` |
| Error Rate | `rate(http_requests_total{status=~"5.."}[5m])` |
| Latency P95 | `histogram_quantile(0.95, http_request_duration_seconds)` |
| Active Orders | Custom gauge from backend |
| DB Connections | `pg_stat_activity_count` |
| Redis Memory | `redis_memory_used_bytes` |
| CPU Usage | `node_cpu_seconds_total` |
| Memory Usage | `node_memory_MemAvailable_bytes` |
| Disk Usage | `node_filesystem_avail_bytes` |
| WebSocket Connections | Custom gauge |

### অ্যালার্ট Rules

```yaml
# docker/prometheus-alerts.yml
groups:
  - name: kazi-alerts
    rules:
      # High error rate
      - alert: HighErrorRate
        expr: rate(http_requests_total{status=~"5.."}[5m]) > 0.05
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "Error rate > 5% for 5 minutes"

      # Server down
      - alert: ServiceDown
        expr: up == 0
        for: 1m
        labels:
          severity: critical

      # High latency
      - alert: HighLatency
        expr: histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m])) > 2
        for: 5m
        labels:
          severity: warning

      # Disk space low
      - alert: DiskSpaceLow
        expr: node_filesystem_avail_bytes{mountpoint="/"} / node_filesystem_size_bytes{mountpoint="/"} < 0.15
        for: 10m
        labels:
          severity: warning

      # Database connections high
      - alert: DBConnectionsHigh
        expr: pg_stat_activity_count > 80
        for: 5m
        labels:
          severity: warning

      # Redis memory high
      - alert: RedisMemoryHigh
        expr: redis_memory_used_bytes / redis_memory_max_bytes > 0.85
        for: 10m
        labels:
          severity: warning
```

### Alert Notification (Lightweight — No PagerDuty)

```
Grafana Alert → Telegram Bot / Discord Webhook / Email

# Telegram bot setup:
# 1. Create bot via @BotFather
# 2. Get chat_id
# 3. Add Telegram notification channel in Grafana
```

---

## 12. লগিং {#12-লগিং}

### Logging Architecture

```
Go Backend (Zap JSON) ──┐
SvelteKit (stdout)      ├──→ Docker JSON log driver
Nginx (access/error)    │         │
Kong (stdout)           ┘         ▼
                              Loki (aggregation)
                                  │
                                  ▼
                              Grafana (search & view)
```

### Go Backend Log Format (Zap — Structured JSON)

```json
{
  "level": "info",
  "ts": "2026-11-16T10:30:00.000Z",
  "caller": "handler.go:45",
  "msg": "order created",
  "request_id": "550e8400-e29b-41d4-a716-446655440000",
  "user_id": "abc-123",
  "order_id": "ord-456",
  "amount": 45000,
  "latency_ms": 23
}
```

### Log Retention

| লগ টাইপ | ধারণকাল | স্টোরেজ |
|---------|---------|---------|
| Application logs | ৩০ দিন | Loki |
| Access logs (Nginx) | ১৪ দিন | Loki |
| Audit logs (security) | ১ বছর | PostgreSQL (audit_logs table) |
| Error logs | ৯০ দিন | Loki + Telegram alert |

---

## 13. স্কেলিং স্ট্র্যাটেজি {#13-স্কেলিং}

### Phase 1: Single Server (0 → 10K users/day)

```
Single VPS (Hetzner CPX31 — 4 vCPU, 8GB)
├── All services on one machine
├── PostgreSQL connection pooling (100 conns)
├── Redis caching (hit rate > 80%)
├── Kong rate limiting
└── Cloudflare CDN for static assets
```

### Phase 2: Vertical Scale (10K → 50K users/day)

```
Upgrade to CPX41 (8 vCPU, 16GB)
├── PostgreSQL: read replicas (optional)
├── Backend: 2 replicas behind Nginx
├── Redis: increase to 1GB
└── Add PgBouncer for connection pooling
```

### Phase 3: Horizontal Scale (50K → 500K users/day)

```
Multiple VPS + Hetzner Load Balancer
├── LB → 2-3 App servers (backend + frontend)
├── Dedicated DB server (CPX41)
├── Dedicated Redis server
├── Cloudflare for CDN + DDoS
└── Object storage (R2) for uploads
```

### Phase 4: Full Scale (500K+ users/day)

```
Kubernetes (K3s on Hetzner)
├── Auto-scaling backend pods
├── PostgreSQL with Patroni (HA)
├── Redis Sentinel/Cluster
├── Kafka for event streaming (replace Redis pub/sub)
├── CDN + Edge caching
└── Multi-region deployment
```

### Scaling Decisions Matrix

| মেট্রিক | থ্রেশহোল্ড | অ্যাকশন |
|---------|-----------|---------|
| CPU > 80% sustained | 15 min | Scale up VPS or add replica |
| Memory > 85% | 10 min | Scale up or optimize queries |
| DB connections > 80% pool | 5 min | Add PgBouncer or scale |
| API latency P95 > 500ms | 10 min | Profile, cache, or scale |
| Error rate > 2% | 5 min | Investigate immediately |
| Disk > 85% | 1 hour | Cleanup logs/backups or expand |

---

## 14. সিকিউরিটি হার্ডেনিং {#14-সিকিউরিটি}

### Server Level

| আইটেম | বাস্তবায়ন |
|--------|-----------|
| SSH Key-only auth | PasswordAuthentication no |
| No root login | PermitRootLogin no |
| UFW Firewall | Only 22, 80, 443 open |
| Fail2ban | SSH brute-force protection |
| Unattended upgrades | Auto security patches |
| Non-root Docker | `kazi` user in containers |

### Application Level

| আইটেম | বাস্তবায়ন |
|--------|-----------|
| HTTPS everywhere | Cloudflare SSL (Full Strict) |
| HSTS | `Strict-Transport-Security` header |
| CSP | Content-Security-Policy via Nginx |
| XSS Protection | `X-Content-Type-Options: nosniff` |
| CORS | Strict origin whitelist (Kong) |
| Rate Limiting | Kong: 300/min API, 10/min auth |
| JWT Rotation | 15min access + 7day refresh |
| SQL Injection | GORM parameterized queries |
| Input Validation | go-playground/validator + Zod |
| Secrets | `.env` files, never in Git |

### Docker Security

```yaml
# All containers run as non-root
security_opt:
  - no-new-privileges:true
read_only: true  # Where possible
```

### Secret Rotation Schedule

| সিক্রেট | রোটেশন সাইকেল |
|---------|--------------|
| JWT secrets | ৯০ দিন |
| DB password | ১৮০ দিন |
| API keys (3rd party) | Provider-dependent |
| SSL certificates | Auto (Cloudflare) |

---

## 15. কস্ট এস্টিমেশন {#15-কস্ট}

### Monthly Cost Breakdown

| আইটেম | Phase 1 (Launch) | Phase 2 (Growth) | Phase 3 (Scale) |
|--------|-----------------|-----------------|-----------------|
| **VPS (Hetzner)** | $15 (CPX31) | $29 (CPX41) | $87 (3x CPX31) |
| **Domain** | $12/year ≈ $1 | $1 | $1 |
| **Cloudflare** | $0 (Free plan) | $0 (Free plan) | $20 (Pro plan) |
| **Email (Resend)** | $0 (Free: 3K/month) | $20 | $20 |
| **SMS (Twilio)** | ~$5 | ~$20 | ~$50 |
| **Gemini AI** | $0 (Free tier) | $5-15 (paid) | $20-50 |
| **Object Storage (R2)** | $0 (Free: 10GB) | $0 | $5 |
| **GitHub** | $0 (Free) | $0 | $0 |
| **Monitoring** | $0 (Self-hosted) | $0 | $0 |
| **মোট** | **~$21/month** | **~$75/month** | **~$233/month** |

### Phase 1 Launch — প্রায় ফ্রি!
- VPS: $15/month (Hetzner)
- সবকিছু ফ্রি টিয়ারে: Cloudflare, Gemini, R2, Resend, GitHub
- **মোট: ~$21/month (~২,৫০০ BDT)**

---

## 16. ফেজ রোলআউট {#16-রোলআউট}

### Phase 1: ফাউন্ডেশন (সপ্তাহ ১)

- [ ] GitHub repo push (private)
- [ ] `.env.example` তৈরি
- [ ] GitHub Actions CI pipeline (test only — no deploy)
- [ ] Dockerfile optimization (layer caching)

### Phase 2: স্টেজিং (সপ্তাহ ২)

- [ ] Hetzner VPS কিনো (CPX31)
- [ ] Server provisioning script চালাও
- [ ] Domain কিনো + Cloudflare setup
- [ ] SSL certificate setup (Cloudflare Origin)
- [ ] `docker-compose.production.yml` deploy
- [ ] Health check verify

### Phase 3: CI/CD (সপ্তাহ ৩)

- [ ] GitHub Actions deploy workflow
- [ ] GHCR image registry setup
- [ ] Auto deploy on push to `main`
- [ ] Database migration in CI pipeline
- [ ] Rollback procedure test

### Phase 4: মনিটরিং (সপ্তাহ ৪)

- [ ] Prometheus + Grafana + Loki deploy
- [ ] Go backend `/metrics` endpoint
- [ ] Grafana dashboards (request rate, latency, errors)
- [ ] Alert rules + Telegram notification
- [ ] Database backup cron job
- [ ] Backup restore test

### Phase 5: প্রোডাকশন (সপ্তাহ ৫)

- [ ] Production `.env` secrets set
- [ ] Final security audit
- [ ] Load test (k6 or hey)
- [ ] DNS switch to production
- [ ] Go live! 🚀

---

## File Structure (নতুন ফাইল)

```
kazi/
├── .github/
│   └── workflows/
│       └── deploy.yml              # CI/CD pipeline
├── docker/
│   ├── Dockerfile.backend          # (existing)
│   ├── Dockerfile.frontend         # (existing)
│   ├── nginx.conf                  # (existing — dev)
│   ├── nginx.production.conf       # (NEW — production)
│   ├── kong.yml                    # (existing — dev)
│   ├── kong.production.yml         # (NEW — production)
│   ├── prometheus.yml              # (NEW — metrics config)
│   └── prometheus-alerts.yml       # (NEW — alert rules)
├── scripts/
│   ├── server-setup.sh             # (NEW — VPS provisioning)
│   ├── backup-db.sh                # (NEW — daily DB backup)
│   ├── backup-full.sh              # (NEW — weekly full backup)
│   ├── restore-db.sh               # (NEW — disaster recovery)
│   └── deploy.sh                   # (NEW — manual deploy fallback)
├── docker-compose.yml              # (existing — dev)
├── docker-compose.production.yml   # (NEW — production overrides)
├── docker-compose.monitoring.yml   # (NEW — Prometheus + Grafana)
├── .env.example                    # (NEW — template)
└── docs/
    └── DEVOPS_PLAN.md              # (this file)
```

---

> **KAZI SuperApp DevOps Plan — সম্পূর্ণ ইনফ্রাস্ট্রাকচার**
> Docker + GitHub Actions + Hetzner VPS + Cloudflare + Prometheus + Grafana
> Phase 1 Launch Cost: **~$21/month (~২,৫০০ BDT)**
