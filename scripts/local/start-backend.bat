@echo off
rem KAZI backend API - runs on THIS machine, talks to the Dockerised infrastructure (start-infra.bat).
title KAZI - Backend API (local)
cd /d "%~dp0..\..\backend"

rem serviceAccountKey.json lives in the repo root, but the .env path is relative -> make it absolute
set "FIREBASE_SERVICE_ACCOUNT_JSON=%~dp0..\..\backend\serviceAccountKey.json"

echo ========================================================
echo Starting KAZI Backend API on http://localhost:8000
echo (configuration is read from the repo-root .env)
echo ========================================================
go run ./cmd/api
echo.
echo Backend stopped.
pause
