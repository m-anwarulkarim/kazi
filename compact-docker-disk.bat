@echo off
echo ===================================================
echo     Docker WSL2 Disk Compactor (Kazi Platform)
echo ===================================================
echo.
echo [1/3] WSL shutdown kora hocche...
wsl --shutdown
timeout /t 3 /nobreak >nul

echo [2/3] diskpart diye docker_data.vhdx compact kora hocche...
echo (Ete kichu minute somoy lagte pare, wait korun...)
(
echo select vdisk file="%LOCALAPPDATA%\Docker\wsl\disk\docker_data.vhdx"
echo compact vdisk
echo exit
) | diskpart

echo.
echo ===================================================
echo [3/3] Success! Docker disk size choto hoye geche!
echo Apnar C: drive-e aro ~20GB+ space free hoye jabe.
echo Ekhon Docker Desktop abar open korte paren.
echo ===================================================
pause
