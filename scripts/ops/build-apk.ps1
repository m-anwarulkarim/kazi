# KAZI SuperApp - 1-Click Android APK Builder
Write-Host "==========================================" -ForegroundColor Cyan
Write-Host "  KAZI SuperApp - Android APK Builder     " -ForegroundColor Green
Write-Host "==========================================" -ForegroundColor Cyan

$env:JAVA_HOME = "C:\Program Files\Eclipse Adoptium\jdk-21.0.13.9-hotspot"
$env:PATH = "$env:JAVA_HOME\bin;$env:PATH"

Write-Host "`n[1/3] Syncing Capacitor Android Assets..." -ForegroundColor Yellow
Set-Location "d:\anwarul karim\Kazi\frontend"
# Installs native plugins listed in package.json (e.g. voice search) before syncing
& npm install
& npx cap sync android

# Clean .gz and .br duplicate files from android assets
Get-ChildItem -Path "d:\anwarul karim\Kazi\frontend\android\app\src\main\assets\public" -Recurse -Include "*.gz", "*.br" -ErrorAction SilentlyContinue | Remove-Item -Force

Write-Host "`n[2/3] Compiling Android APK with Gradle..." -ForegroundColor Yellow
Set-Location "d:\anwarul karim\Kazi\frontend\android"
.\gradlew.bat assembleDebug

if ($LASTEXITCODE -eq 0) {
    Write-Host "`n[3/3] Copying APK to root directory..." -ForegroundColor Yellow
    Copy-Item -Path "d:\anwarul karim\Kazi\frontend\android\app\build\outputs\apk\debug\app-debug.apk" -Destination "d:\anwarul karim\Kazi\KAZI-SuperApp-debug.apk" -Force
    Write-Host "`n==========================================" -ForegroundColor Green
    Write-Host " SUCCESS! APK Created Successfully:       " -ForegroundColor Green
    Write-Host " d:\anwarul karim\Kazi\KAZI-SuperApp-debug.apk" -ForegroundColor White
    Write-Host "==========================================" -ForegroundColor Green
} else {
    Write-Host "`nBuild Failed. Check error messages above." -ForegroundColor Red
}
