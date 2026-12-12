# KAZI Merchant - Android APK Builder (package com.kazi.merchant, opens /merchant)
$env:JAVA_HOME = "C:\Program Files\Eclipse Adoptium\jdk-21.0.13.9-hotspot"
$env:PATH = "$env:JAVA_HOME\bin;$env:PATH"

Set-Location "d:\anwarul karim\Kazi\frontend"
$env:KAZI_APP = "merchant"
& npx cap sync android

# Since server.url loads https://kaziai.tech/merchant live, strip unused 58MB+ local web bundles/media
# while keeping capacitor.config.json, capacitor.plugins.json, native-bridge.js, and a clean offline fallback.
$publicDir = "d:\anwarul karim\Kazi\frontend\android\app\src\main\assets\public"
if (Test-Path $publicDir) {
    Get-ChildItem -Path $publicDir -Force | Remove-Item -Recurse -Force
} else {
    New-Item -ItemType Directory -Force -Path $publicDir | Out-Null
}
@'
<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover" />
  <title>KAZI Merchant</title>
  <style>
    body{margin:0;min-height:100vh;display:flex;align-items:center;justify-content:center;background:#0d0914;color:#fff;font-family:system-ui,-apple-system,sans-serif;text-align:center;padding:24px}
    .card{max-width:340px;background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:28px 24px}
    h1{font-size:20px;margin:0 0 8px}
    p{font-size:13px;color:#cbd5e1;margin:0 0 18px;line-height:1.5}
    a{display:inline-block;padding:10px 20px;border-radius:12px;background:#f97316;color:#fff;text-decoration:none;font-weight:700;font-size:13px}
  </style>
</head>
<body>
  <div class="card">
    <h1>KAZI Merchant</h1>
    <p>Connecting to live server... Please check your internet connection if this takes more than a few seconds.</p>
    <a href="https://kaziai.tech/merchant">Retry Connection</a>
  </div>
</body>
</html>
'@ | Set-Content -Path (Join-Path $publicDir "index.html") -Encoding UTF8

Set-Location "d:\anwarul karim\Kazi\frontend\android"
.\gradlew.bat :app:clean assembleDebug -PmerchantApp
$ok = ($LASTEXITCODE -eq 0)

# Restore customer-app Capacitor config so build-apk.ps1 stays correct
Remove-Item Env:KAZI_APP -ErrorAction SilentlyContinue
Set-Location "d:\anwarul karim\Kazi\frontend"
& npx cap sync android

if ($ok) {
    $outDir = "d:\anwarul karim\Kazi\mobile_apps"
    New-Item -ItemType Directory -Force -Path $outDir | Out-Null
    Copy-Item -Path "d:\anwarul karim\Kazi\frontend\android\app\build\outputs\apk\debug\app-debug.apk" -Destination "$outDir\KAZI-Merchant-latest.apk" -Force
    Write-Host "SUCCESS: $outDir\KAZI-Merchant-latest.apk" -ForegroundColor Green
} else {
    Write-Host "Build Failed." -ForegroundColor Red
    exit 1
}
