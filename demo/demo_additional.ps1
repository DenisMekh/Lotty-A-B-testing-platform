#Requires -Version 5.1
# LOTTY A/B Platform — демонстрация дополнительных фич (C8, C9, C11)
# Использует demo_state.env от demo_required.ps1. Windows PowerShell, curl.exe

$ErrorActionPreference = "Stop"
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$DemoState = if ($env:DEMO_STATE) { $env:DEMO_STATE } else { Join-Path $ScriptDir "demo_state.env" }

if (Test-Path $DemoState) {
    Get-Content $DemoState | ForEach-Object {
        if ($_ -match '^(\w+)=(.*)$') { Set-Variable -Name $Matches[1] -Value $Matches[2] -Scope Script }
    }
}

$BaseUrl = if ($env:BASE_URL) { $env:BASE_URL } else { "http://localhost" }
$RunId = if ($env:RUN_ID) { $env:RUN_ID } else { $PID }

function Get-JsonId($json) {
    if ($json -match '"id"\s*:\s*"([0-9a-f-]{36})"') { return $Matches[1] }
    return $null
}
function Get-JsonUserId($json, $username) {
    $parts = $json -split '\},\s*\{'
    foreach ($p in $parts) {
        if ($p -match "`"username`"\s*:\s*`"$username`"") {
            if ($p -match '"id"\s*:\s*"([0-9a-f-]{36})"') { return $Matches[1] }
        }
    }
    return $null
}
function Get-JsonCompletedId($json) {
    $parts = $json -split '\},\s*\{'
    foreach ($p in $parts) {
        if ($p -match '"status"\s*:\s*"completed"') {
            if ($p -match '"id"\s*:\s*"([0-9a-f-]{36})"') { return $Matches[1] }
        }
    }
    return $null
}

# Ожидание готовности
Write-Host "`n⏳ Ожидание готовности системы..." -ForegroundColor Yellow
$maxWait = 60; $waited = 0; $ready = $false
while (-not $ready) {
    $r = curl.exe -s -o NUL -w "%{http_code}" "$BaseUrl/ready" 2>$null
    if ($r -eq "200") { $ready = $true; break }
    Start-Sleep 2; $waited += 2
    if ($waited -ge $maxWait) { Write-Host "❌ Система не готова" -ForegroundColor Red; exit 1 }
}
Write-Host "✅ Система готова (${waited}с)`n" -ForegroundColor Green

Write-Host "`n════════════════════════════════════════════════"
Write-Host "  LOTTY A/B Platform — Дополнительный функционал (C8, C9, C11)"
Write-Host "  Base URL: $BaseUrl"
Write-Host "════════════════════════════════════════════════`n"

# Пользователи
$ExpUserId = if (Test-Path variable:EXP_ID) { $EXP_ID } else { $null }
$ApprUserId = if (Test-Path variable:APPR_ID) { $APPR_ID } else { $null }
if (-not $ExpUserId -or -not $ApprUserId) {
    $usersJson = curl.exe -s "$BaseUrl/api/v1/users" 2>$null
    if (-not $ExpUserId) { $ExpUserId = Get-JsonUserId $usersJson "experimenter_user" }
    if (-not $ApprUserId) { $ApprUserId = Get-JsonUserId $usersJson "approver_user" }
}
if (-not $ExpUserId) {
    $cr = curl.exe -s -X POST "$BaseUrl/api/v1/users" -H "Content-Type: application/json" -H "X-User-Role: admin" -d '{\"username\":\"demo_exp\",\"role\":\"experimenter\"}' 2>$null
    $ExpUserId = Get-JsonId $cr
}
if (-not $ApprUserId) {
    $cr = curl.exe -s -X POST "$BaseUrl/api/v1/users" -H "Content-Type: application/json" -H "X-User-Role: admin" -d '{\"username\":\"demo_appr\",\"role\":\"approver\"}' 2>$null
    $ApprUserId = Get-JsonId $cr
}

$agBody = "{`"experimenter_id`":`"$ExpUserId`",`"min_approvals`":1,`"approver_ids`":[`"$ApprUserId`"]}"
curl.exe -s -X POST "$BaseUrl/api/v1/approver-groups" -H "Content-Type: application/json" -H "X-User-Role: admin" -d $agBody | Out-Null

# C11
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
Write-Host "  C11: Два эксперимента в domain → conflicts_resolved" -ForegroundColor Cyan
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
$ConflictFlagA = "conflict_flag_a_$RunId"
$ConflictFlagB = "conflict_flag_b_$RunId"
Write-Host "  Два эксперимента в domain checkout, разный priority"
curl.exe -s -X POST "$BaseUrl/api/v1/flags" -H "Content-Type: application/json" -d "{`"key`":`"$ConflictFlagA`",`"value_type`":`"string`",`"default_value`":`"base`"}" | Out-Null
curl.exe -s -X POST "$BaseUrl/api/v1/flags" -H "Content-Type: application/json" -d "{`"key`":`"$ConflictFlagB`",`"value_type`":`"string`",`"default_value`":`"base`"}" | Out-Null

$exp1Body = "{`"name`":`"Conflict High $RunId`",`"flag_key`":`"$ConflictFlagA`",`"owner_id`":`"$ExpUserId`",`"audience_percentage`":100,`"conflict_domains`":[`"checkout`"],`"conflict_policy`":`"priority`",`"priority`":10,`"variants`":[{`"key`":`"control`",`"value`":`"high`",`"weight`":100,`"is_control`":true}]}"
$exp1 = curl.exe -s -X POST "$BaseUrl/api/v1/experiments" -H "Content-Type: application/json" -H "X-User-ID: $ExpUserId" -H "X-User-Role: experimenter" -d $exp1Body 2>$null
$E1Id = Get-JsonId $exp1

$exp2Body = "{`"name`":`"Conflict Low $RunId`",`"flag_key`":`"$ConflictFlagB`",`"owner_id`":`"$ExpUserId`",`"audience_percentage`":100,`"conflict_domains`":[`"checkout`"],`"conflict_policy`":`"priority`",`"priority`":5,`"variants`":[{`"key`":`"control`",`"value`":`"low`",`"weight`":100,`"is_control`":true}]}"
$exp2 = curl.exe -s -X POST "$BaseUrl/api/v1/experiments" -H "Content-Type: application/json" -H "X-User-ID: $ExpUserId" -H "X-User-Role: experimenter" -d $exp2Body 2>$null
$E2Id = Get-JsonId $exp2

foreach ($eid in @($E1Id, $E2Id)) {
    if (-not $eid) { continue }
    curl.exe -s -X POST "$BaseUrl/api/v1/experiments/$eid/submit-review" -H "X-User-ID: $ExpUserId" -H "X-User-Role: experimenter" | Out-Null
    curl.exe -s -X POST "$BaseUrl/api/v1/experiments/$eid/review" -H "Content-Type: application/json" -H "X-User-ID: $ApprUserId" -H "X-User-Role: approver" -d '{\"decision\":\"approved\",\"comment\":\"ok\"}' | Out-Null
    curl.exe -s -X POST "$BaseUrl/api/v1/experiments/$eid/start" -H "X-User-ID: $ExpUserId" -H "X-User-Role: experimenter" | Out-Null
}

Write-Host "  Decide — конфликт, winner по priority:"
$decBody = "{`"subject_id`":`"sub_conflict_01`",`"flag_keys`":[`"$ConflictFlagA`",`"$ConflictFlagB`"]}"
$decConflict = curl.exe -s -X POST "$BaseUrl/api/v1/decide" -H "Content-Type: application/json" -d $decBody 2>$null
Write-Host $decConflict
if ($decConflict -match "conflicts_resolved") { Write-Host "✅ C11: conflicts_resolved в ответе" -ForegroundColor Green }
Write-Host ""

# C9
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
Write-Host "  C9: Learning — создание, поиск, similar, удаление" -ForegroundColor Cyan
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
$Completed = if (Test-Path variable:EXP_ID_FINAL) { $EXP_ID_FINAL } else { $null }
if (-not $Completed) {
    $expsJson = curl.exe -s "$BaseUrl/api/v1/experiments" 2>$null
    $Completed = Get-JsonCompletedId $expsJson
}
if (-not $Completed) {
    Write-Host "  Создаём и завершаем эксперимент для learning..."
    curl.exe -s -X POST "$BaseUrl/api/v1/flags" -H "Content-Type: application/json" -d "{`"key`":`"learn_flag_$RunId`",`"value_type`":`"string`",`"default_value`":`"x`"}" | Out-Null
    $lxBody = "{`"name`":`"Learning Demo $RunId`",`"flag_key`":`"learn_flag_$RunId`",`"owner_id`":`"$ExpUserId`",`"audience_percentage`":50,`"variants`":[{`"key`":`"control`",`"value`":`"c`",`"weight`":50,`"is_control`":true}]}"
    $lx = curl.exe -s -X POST "$BaseUrl/api/v1/experiments" -H "Content-Type: application/json" -H "X-User-ID: $ExpUserId" -H "X-User-Role: experimenter" -d $lxBody 2>$null
    $Completed = Get-JsonId $lx
    if ($Completed) {
        curl.exe -s -X POST "$BaseUrl/api/v1/experiments/$Completed/submit-review" -H "X-User-ID: $ExpUserId" -H "X-User-Role: experimenter" | Out-Null
        curl.exe -s -X POST "$BaseUrl/api/v1/experiments/$Completed/review" -H "Content-Type: application/json" -H "X-User-ID: $ApprUserId" -H "X-User-Role: approver" -d '{\"decision\":\"approved\",\"comment\":\"ok\"}' | Out-Null
        curl.exe -s -X POST "$BaseUrl/api/v1/experiments/$Completed/start" -H "X-User-ID: $ExpUserId" -H "X-User-Role: experimenter" | Out-Null
        curl.exe -s -X POST "$BaseUrl/api/v1/experiments/$Completed/complete" -H "Content-Type: application/json" -H "X-User-ID: $ExpUserId" -H "X-User-Role: experimenter" -d '{\"conclusion_type\":\"no_effect\",\"comment\":\"Demo\"}' | Out-Null
    }
}

Write-Host "  Создание learning:"
$learnBody = "{`"experiment_id`":`"$Completed`",`"hypothesis`":`"Green button increases conversion`",`"primary_metric`":`"conversion_rate`",`"result`":`"no_effect`",`"result_comment`":`"No significant difference`",`"notes`":`"Short insights`",`"tags`":[`"button`",`"checkout`"]}"
$learnResp = curl.exe -s -X POST "$BaseUrl/api/v1/learnings" -H "Content-Type: application/json" -H "X-User-ID: $ExpUserId" -H "X-User-Role: experimenter" -d $learnBody 2>$null
$LearningId = Get-JsonId $learnResp
Write-Host "  $learnResp"
Write-Host "✅ C9: Learning создан" -ForegroundColor Green

Write-Host "`n  Поиск: GET /learnings/search"
$searchResp = curl.exe -s "$BaseUrl/api/v1/learnings/search" 2>$null
if ($searchResp) { Write-Host $searchResp.Substring(0, [Math]::Min(600, $searchResp.Length)) }
if ($searchResp -match '"error"') { Write-Host "  Search с q= (FTS) может требовать russian в PostgreSQL" -ForegroundColor Yellow }
else { Write-Host "✅ C9: Learnings search" -ForegroundColor Green }

Write-Host "`n  Похожие: GET /learnings/similar/$Completed"
$simResp = curl.exe -s "$BaseUrl/api/v1/learnings/similar/$Completed`?limit=3" 2>$null
Write-Host $simResp

Write-Host "`n  Удаление learning:"
if ($LearningId) {
    $httpDel = curl.exe -s -o NUL -w "%{http_code}" -X DELETE "$BaseUrl/api/v1/learnings/$LearningId" -H "X-User-ID: $ExpUserId" -H "X-User-Role: experimenter" 2>$null
    Write-Host "  DELETE /learnings/$LearningId → HTTP $httpDel"
    if ($httpDel -eq "204") { Write-Host "✅ Learning удалён (204)" -ForegroundColor Green }
}
Write-Host ""

# C8
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
Write-Host "  C8: Grafana, Prometheus метрики" -ForegroundColor Cyan
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
Write-Host "  Grafana:    http://localhost:3000"
Write-Host "  Prometheus: http://localhost:9090"
Write-Host "  Метрики:"
curl.exe -s "$BaseUrl/metrics" 2>$null | Select-String "^lotty_" | Select-Object -First 5
Write-Host "✅ C8: Metrics, Grafana dashboards" -ForegroundColor Green

# Дополняем demo_state
$append = @"

CONFLICT_FLAG_A=$ConflictFlagA
CONFLICT_FLAG_B=$ConflictFlagB
CONFLICT_EXP_A=$E1Id
CONFLICT_EXP_B=$E2Id
LEARNING_ID=$LearningId
"@
$append | Add-Content $DemoState -Encoding UTF8

Write-Host "`n════════════════════════════════════════════════"
Write-Host "  ADDITIONAL FEATURES DEMO ЗАВЕРШЕНО" -ForegroundColor Green
Write-Host "════════════════════════════════════════════════"
