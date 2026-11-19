@echo off
title KAZI - Clean Docker Cache
echo ========================================================
echo Cleaning unused Docker build cache and temporary layers...
echo (Your databases and volumes are completely safe)
echo ========================================================
docker builder prune -a -f
docker image prune -f
echo.
echo [DONE] Docker cache cleared successfully!
pause
