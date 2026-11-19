@echo off
title KAZI - Backend API (Local Dev)
echo ========================================================
echo Starting KAZI Backend API on http://localhost:8000
echo ========================================================
cd backend
go run ./cmd/api/main.go
pause
