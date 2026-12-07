@echo off
rem KAZI background worker (Kafka consumers, dispatch watcher, reconcilers) - runs on THIS machine.
title KAZI - Worker (local)
cd /d "%~dp0..\..\backend"

set "FIREBASE_SERVICE_ACCOUNT_JSON=%~dp0..\..\backend\serviceAccountKey.json"

echo ========================================================
echo Starting KAZI Worker (event processing / dispatch watcher)
echo ========================================================
go run ./cmd/worker
echo.
echo Worker stopped.
pause
