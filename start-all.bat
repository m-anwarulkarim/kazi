@echo off
rem ============================================================================
rem  KAZI - one click LOCAL DEV MODE
rem    Docker : infrastructure (DB, Redis, Kafka, NATS, search, storage, Nginx, Kong)
rem    Local  : backend API, worker, frontend (each in its own window)
rem ============================================================================
title KAZI - Start All
cd /d "%~dp0"

call "%~dp0start-infra.bat" nopause
if errorlevel 1 exit /b 1

start "KAZI - Backend API (local)" cmd /k call "%~dp0start-backend.bat"
start "KAZI - Worker (local)"      cmd /k call "%~dp0start-worker.bat"
start "KAZI - Frontend (local)"    cmd /k call "%~dp0start-frontend.bat"

echo.
echo ========================================================
echo  KAZI is starting. Give the backend ~20 seconds to compile.
echo.
echo   Frontend (hot reload) : http://localhost:3000
echo   Via gateway           : http://localhost        (Kong rate limits / CORS like production)
echo   Admin console         : http://localhost:3000/admin/login
echo   Backend health        : http://localhost:8000/api/v1/health
echo.
echo  Stop everything with stop-all.bat
echo ========================================================
ping 127.0.0.1 -n 9 >nul
