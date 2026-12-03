param(
    [Parameter(Mandatory = $true)]
    [string]$VpsHost,
    [string]$VpsUser = "root",
    [int]$LocalDbPort = 5433,
    [int]$RemoteDbPort = 5432,
    [int]$LocalRedisPort = 6379,
    [int]$RemoteRedisPort = 6379,
    [int]$LocalMediaPort = 9000,
    [int]$RemoteMediaPort = 9000
)

Write-Host "Opening SSH tunnel to $VpsUser@$VpsHost ..." -ForegroundColor Cyan
Write-Host "  Postgres : localhost:$LocalDbPort -> 127.0.0.1:$RemoteDbPort"
Write-Host "  Redis    : localhost:$LocalRedisPort -> 127.0.0.1:$RemoteRedisPort"
Write-Host "  Media/S3 : localhost:$LocalMediaPort -> 127.0.0.1:$RemoteMediaPort"
Write-Host ""
Write-Host "Keep this window open while running:" -ForegroundColor Green
Write-Host "  1) cd backend; go run ./cmd/api"
Write-Host "  2) cd frontend; npm run dev"
Write-Host ""

ssh -N `
    -L "${LocalDbPort}:127.0.0.1:${RemoteDbPort}" `
    -L "${LocalRedisPort}:127.0.0.1:${RemoteRedisPort}" `
    -L "${LocalMediaPort}:127.0.0.1:${RemoteMediaPort}" `
    "${VpsUser}@${VpsHost}"
