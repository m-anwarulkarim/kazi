@echo off
rem KAZI frontend (SvelteKit + Vite hot reload) - runs on THIS machine.
title KAZI - Frontend (local)
cd /d "%~dp0..\..\frontend"

if not exist node_modules (
  echo Installing frontend dependencies ^(first run^)...
  call npm install
)

echo ========================================================
echo Starting KAZI Frontend on http://localhost:3000  (hot reload)
echo Also reachable through the gateway at http://localhost
echo ========================================================
call npm run dev
echo.
echo Frontend stopped.
pause
