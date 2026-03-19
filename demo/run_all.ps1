#Requires -Version 5.1
# LOTTY A/B Platform — полный демо-прогон (обязательный + дополнительный функционал)
# Запуск: .\demo\run_all.ps1
# Для Windows native (PowerShell). На macOS/Linux используйте ./demo/run_all.sh

$ErrorActionPreference = "Stop"
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path

Write-Host ""
Write-Host "╔══════════════════════════════════════════════╗" -ForegroundColor Cyan
Write-Host "║     LOTTY A/B PLATFORM — ПОЛНОЕ ДЕМО         ║" -ForegroundColor Cyan
Write-Host "╚══════════════════════════════════════════════╝" -ForegroundColor Cyan

# Ожидание готовности
Write-Host "`n⏳ Ожидание готовности системы..." -ForegroundColor Yellow
$maxWait = 60
$waited = 0
$ready = $false
while (-not $ready) {
    $resp = curl.exe -s -o NUL -w "%{http_code}" "http://localhost/ready" 2>$null
    if ($resp -eq "200") { $ready = $true; break }
    Start-Sleep 2
    $waited += 2
    if ($waited -ge $maxWait) {
        Write-Host "❌ Система не готова за ${maxWait}с" -ForegroundColor Red
        exit 1
    }
}
Write-Host "✅ Система готова (${waited}с)`n" -ForegroundColor Green

if (-not $env:RUN_ID) { $env:RUN_ID = $PID }
$env:DEMO_STATE = Join-Path $ScriptDir "demo_state.env"

Write-Host "RUN_ID=$($env:RUN_ID) (общий для обязательного и дополнительного демо)`n"

& (Join-Path $ScriptDir "demo_required.ps1")
Write-Host "`n════════════════════════════════════════════════`n"
& (Join-Path $ScriptDir "demo_additional.ps1")

Write-Host "`n╔══════════════════════════════════════════════╗" -ForegroundColor Green
Write-Host "║           ДЕМО ЗАВЕРШЕНО УСПЕШНО             ║" -ForegroundColor Green
Write-Host "╠══════════════════════════════════════════════╣" -ForegroundColor Green
Write-Host "║  Grafana:    http://localhost:3000            ║" -ForegroundColor Green
Write-Host "║  Swagger:    http://localhost/swagger/index.html ║" -ForegroundColor Green
Write-Host "║  Prometheus: http://localhost:9090            ║" -ForegroundColor Green
Write-Host "╚══════════════════════════════════════════════╝" -ForegroundColor Green
Write-Host "`nДля точечного запуска команд:"
Write-Host "  Get-Content demo/demo_state.env | ForEach-Object { if (`$_ -match '^(\w+)=(.*)$') { Set-Variable -Name `$Matches[1] -Value `$Matches[2] } }"
Write-Host "  demo/MANUAL_REQUIRED.md (B1–B10) | demo/MANUAL_ADDITIONAL.md (C8, C9, C11)`n"
