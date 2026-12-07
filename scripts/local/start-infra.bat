@echo off
rem ============================================================================
rem  KAZI - Docker infrastructure for LOCAL DEV MODE
rem  Docker runs: Postgres, PgBouncer, Redis, Kafka, NATS, Meilisearch, SeaweedFS, Nginx, Kong
rem  You run locally: backend (start-backend.bat), worker (start-worker.bat), frontend (start-frontend.bat)
rem  Pass "nopause" as the first argument to skip the final pause (used by start-all.bat).
rem ============================================================================
title KAZI - Docker Infrastructure
cd /d "%~dp0..\.."

echo ========================================================
echo Starting KAZI infrastructure in Docker (local-dev mode)...
echo ========================================================

rem App containers must NOT run in this mode (backend/worker/frontend run on this machine).
docker stop kazi_backend kazi_worker kazi_frontend >nul 2>&1

docker compose -f docker-compose.yml -f docker-compose.local.yml up -d --wait postgres pgbouncer redis kafka nats meilisearch seaweedfs nginx kong
if errorlevel 1 (
  echo.
  echo [ERROR] Docker infrastructure failed to start. Is Docker Desktop running?
  if /i not "%~1"=="nopause" pause
  exit /b 1
)

echo.
echo [OK] Infrastructure is UP and healthy:
echo   PostgreSQL  : localhost:5433   (PgBouncer: localhost:6432)
echo   Redis       : localhost:6379
echo   Kafka       : localhost:9094
echo   NATS        : localhost:4222
echo   Meilisearch : http://localhost:7700
echo   S3 storage  : http://localhost:9000
echo   Gateway     : http://localhost   (Kong -^> Nginx -^> your local backend :8000 / frontend :3000)
echo.
echo Next: start-backend.bat, start-worker.bat, start-frontend.bat   (or just start-all.bat)
echo.
if /i not "%~1"=="nopause" pause
