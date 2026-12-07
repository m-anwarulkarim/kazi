#!/usr/bin/env bash
set -euo pipefail
echo "[KAZI] Provisioning Ubuntu VPS for production..."
sudo apt-get update && sudo apt-get install -y ca-certificates curl gnupg ufw fail2ban
if ! command -v docker >/dev/null 2>&1; then
  curl -fsSL https://get.docker.com | sh
  sudo usermod -aG docker "$USER"
fi
sudo mkdir -p /opt/kazi/backups/pg/wal /opt/kazi/ssl
sudo ufw allow OpenSSH
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw --force enable
echo "[KAZI] Server setup complete."
