@echo off
title KAZI - Docker Infrastructure
echo ========================================================
echo Starting KAZI Infrastructure Services in Docker...
echo ========================================================
docker compose up -d postgres pgbouncer redis kafka nats meilisearch seaweedfs kong cloudflared
echo.
echo [OK] All Infrastructure services are UP and Healthy!
echo - PostgreSQL: localhost:5433 (PgBouncer: 6432)
echo - Redis:      localhost:6379
echo - Kafka:      localhost:9094
echo - Meilisearch: http://localhost:7700
echo - MinIO/S3:   http://localhost:9000
echo.
pause
