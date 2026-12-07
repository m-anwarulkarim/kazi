@echo off
rem Stops the local backend / worker / frontend windows and the Docker infrastructure (data is kept).
title KAZI - Stop All
cd /d "%~dp0..\.."

echo Closing local app windows...
taskkill /F /T /FI "WINDOWTITLE eq KAZI - Backend API (local)*" >nul 2>&1
taskkill /F /T /FI "WINDOWTITLE eq KAZI - Worker (local)*" >nul 2>&1
taskkill /F /T /FI "WINDOWTITLE eq KAZI - Frontend (local)*" >nul 2>&1

echo Stopping Docker infrastructure (volumes/data are kept)...
docker compose -f docker-compose.yml -f docker-compose.local.yml stop

echo.
echo [OK] Everything is stopped. Start again with start-all.bat
pause
