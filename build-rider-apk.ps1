# KAZI Rider - Android APK Builder (package com.kazi.rider, opens /rider)
$env:JAVA_HOME = "C:\Program Files\Eclipse Adoptium\jdk-21.0.13.9-hotspot"
$env:PATH = "$env:JAVA_HOME\bin;$env:PATH"

Set-Location "d:\anwarul karim\Kazi\frontend"
$env:KAZI_APP = "rider"
& npm install
& npx cap sync android
Get-ChildItem -Path "d:\anwarul karim\Kazi\frontend\android\app\src\main\assets\public" -Recurse -Include "*.gz", "*.br" -ErrorAction SilentlyContinue | Remove-Item -Force

Set-Location "d:\anwarul karim\Kazi\frontend\android"
.\gradlew.bat assembleDebug -PriderApp
$ok = ($LASTEXITCODE -eq 0)

# Restore customer-app Capacitor config so build-apk.ps1 stays correct
Remove-Item Env:KAZI_APP
Set-Location "d:\anwarul karim\Kazi\frontend"
& npx cap sync android

if ($ok) {
    Copy-Item -Path "d:\anwarul karim\Kazi\frontend\android\app\build\outputs\apk\debug\app-debug.apk" -Destination "d:\anwarul karim\Kazi\KAZI-Rider-debug.apk" -Force
    Write-Host "SUCCESS: d:\anwarul karim\Kazi\KAZI-Rider-debug.apk" -ForegroundColor Green
} else {
    Write-Host "Build Failed." -ForegroundColor Red
}
