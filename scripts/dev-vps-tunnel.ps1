param(
    [string]$VpsHost = "187.124.209.138",
    [string]$VpsUser = "root",
    [string]$SshKey = "$env:USERPROFILE\.ssh\kazi_vps",
    [int]$LocalDbPort = 5433,
    [int]$RemoteDbPort = 6432,
    [int]$LocalRedisPort = 6379,
    [int]$RemoteRedisPort = 6379,
    [int]$LocalMediaPort = 9000,
    [int]$RemoteMediaPort = 9000
)

Write-Host "Opening SSH tunnel to $VpsUser@$VpsHost ..." -ForegroundColor Cyan
Write-Host "  Postgres    : localhost:$LocalDbPort -> 127.0.0.1:$RemoteDbPort"
Write-Host "  Redis       : localhost:$LocalRedisPort -> 127.0.0.1:$RemoteRedisPort"
Write-Host "  Media/S3    : localhost:$LocalMediaPort -> 127.0.0.1:$RemoteMediaPort"
Write-Host "  Meilisearch : localhost:7700 -> 127.0.0.1:7700"
Write-Host "  NATS        : localhost:4222 -> 127.0.0.1:4222"
Write-Host ""
Write-Host "Keep this window open while running:" -ForegroundColor Green
Write-Host "  1) cd backend; go run ./cmd/api"
Write-Host "  2) cd frontend; npm run dev"
Write-Host ""

ssh -i "$SshKey" -o StrictHostKeyChecking=accept-new -N `
    -L "${LocalDbPort}:127.0.0.1:${RemoteDbPort}" `
    -L "${LocalRedisPort}:127.0.0.1:${RemoteRedisPort}" `
    -L "${LocalMediaPort}:127.0.0.1:${RemoteMediaPort}" `
    -L "7700:127.0.0.1:7700" `
    -L "4222:127.0.0.1:4222" `
    "${VpsUser}@${VpsHost}"
