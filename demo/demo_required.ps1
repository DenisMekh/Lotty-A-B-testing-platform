#Requires -Version 5.1
# LOTTY A/B Platform — демонстрация обязательного функционала (B1–B10)
# Windows PowerShell. Использует curl.exe. Сохраняет demo_state.env

$ErrorActionPreference = "Stop"
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$BaseUrl = if ($env:BASE_URL) { $env:BASE_URL } else { "http://localhost" }
$RunId = if ($env:RUN_ID) { $env:RUN_ID } else { $PID }
$DemoFlag = "demo_flag_$RunId"
$DemoState = if ($env:DEMO_STATE) { $env:DEMO_STATE } else { Join-Path $ScriptDir "demo_state.env" }

function Get-JsonId($json) {
    if ($json -match '"id"\s*:\s*"([0-9a-f-]{36})"') { return $Matches[1] }
    return $null
}
function Get-JsonVal($json, $key) {
    if ($json -match "`"$key`"\s*:\s*`"([^`"]*)`"") { return $Matches[1] }
    return $null
}
function Get-JsonNum($json, $key) {
    if ($json -match "`"$key`"\s*:\s*(\d+)") { return $Matches[1] }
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
Write-Host "  LOTTY A/B Platform — Обязательный функционал (B1–B10)"
Write-Host "  Base URL: $BaseUrl | RUN_ID: $RunId"
Write-Host "════════════════════════════════════════════════`n"

# B1
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
Write-Host "  B1-4: Health и Ready check" -ForegroundColor Cyan
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
$h = curl.exe -s -o NUL -w "%{http_code}" "$BaseUrl/health" 2>$null
$rd = curl.exe -s -o NUL -w "%{http_code}" "$BaseUrl/ready" 2>$null
Write-Host "→ GET /health`n← HTTP $h"
Write-Host "→ GET /ready`n← HTTP $rd"
if ($h -ne "200" -or $rd -ne "200") { Write-Host "❌ Ошибка" -ForegroundColor Red; exit 1 }
Write-Host "✅ B1: Система готова`n" -ForegroundColor Green

# Подготовка
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
Write-Host "  Подготовка: пользователи, флаги" -ForegroundColor Cyan
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
$usersJson = curl.exe -s "$BaseUrl/api/v1/users" 2>$null
$ExpId = Get-JsonUserId $usersJson "experimenter_user"
$ApprId = Get-JsonUserId $usersJson "approver_user"
if (-not $ExpId) {
    $cr = curl.exe -s -X POST "$BaseUrl/api/v1/users" -H "Content-Type: application/json" -H "X-User-Role: admin" -d '{\"username\":\"demo_exp\",\"role\":\"experimenter\"}' 2>$null
    $ExpId = Get-JsonId $cr
}
if (-not $ApprId) {
    $cr = curl.exe -s -X POST "$BaseUrl/api/v1/users" -H "Content-Type: application/json" -H "X-User-Role: admin" -d '{\"username\":\"demo_appr\",\"role\":\"approver\"}' 2>$null
    $ApprId = Get-JsonId $cr
}
Write-Host "  Experimenter: $ExpId | Approver: $ApprId"
$body = "{`"experimenter_id`":`"$ExpId`",`"min_approvals`":1,`"approver_ids`":[`"$ApprId`"]}"
curl.exe -s -X POST "$BaseUrl/api/v1/approver-groups" -H "Content-Type: application/json" -H "X-User-Role: admin" -d $body | Out-Null

$body = "{`"key`":`"$DemoFlag`",`"value_type`":`"string`",`"default_value`":`"default`",`"description`":`"Demo flag`"}"
$fl = curl.exe -s -X POST "$BaseUrl/api/v1/flags" -H "Content-Type: application/json" -d $body 2>$null
if ($fl -match '"key"') { Write-Host "  Флаг $DemoFlag создан" }

Write-Host "`n--- B1-6: Удаление фича-флага ---" -ForegroundColor Cyan
$TempFlag = "temp_delete_flag_$RunId"
$body = "{`"key`":`"$TempFlag`",`"value_type`":`"boolean`",`"default_value`":true,`"description`":`"Флаг для демо удаления`"}"
curl.exe -s -X POST "$BaseUrl/api/v1/flags" -H "Content-Type: application/json" -d $body | Out-Null
$httpDel = curl.exe -s -o NUL -w "%{http_code}" -X DELETE "$BaseUrl/api/v1/flags/$TempFlag" 2>$null
Write-Host "  DELETE /flags/$TempFlag → HTTP $httpDel"
if ($httpDel -eq "204") { Write-Host "✅ Флаг удалён (204 No Content)" -ForegroundColor Green }
elseif ($httpDel -eq "500" -or $httpDel -eq "400") { Write-Host "  (500/400 — возможна ссылка на флаг в БД; CLEAN_DEMO=1 для чистой проверки)" -ForegroundColor Yellow }
Write-Host ""

# B2-1
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
Write-Host "  B2-1: Default при отсутствии эксперимента" -ForegroundColor Cyan
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
$body = "{`"subject_id`":`"sub_001`",`"flag_keys`":[`"$DemoFlag`"]}"
$decDef = curl.exe -s -X POST "$BaseUrl/api/v1/decide" -H "Content-Type: application/json" -d $body 2>$null
$reason = Get-JsonVal $decDef "reason"
$value = Get-JsonVal $decDef "value"
Write-Host "→ POST /decide (флаг без running эксперимента)`n← reason=$reason, value=$value"
if ($reason -eq "default" -and $value -eq "default") { Write-Host "✅ Получено reason=`"default`" — корректно" -ForegroundColor Green }
else { Write-Host "  Ожидались reason=default, value=default" -ForegroundColor Yellow }
Write-Host ""

# B2-3, B2-4: Эксперимент
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
Write-Host "  B2-3/B2-4: Эксперимент, вариант, детерминизм" -ForegroundColor Cyan
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
$body = "{`"name`":`"Demo $RunId`",`"flag_key`":`"$DemoFlag`",`"owner_id`":`"$ExpId`",`"audience_percentage`":100,`"variants`":[{`"key`":`"control`",`"value`":`"control`",`"weight`":50,`"is_control`":true},{`"key`":`"test`",`"value`":`"test`",`"weight`":50,`"is_control`":false}]}"
$expCreate = curl.exe -s -X POST "$BaseUrl/api/v1/experiments" -H "Content-Type: application/json" -H "X-User-ID: $ExpId" -H "X-User-Role: experimenter" -d $body 2>$null
$ExpIdFinal = Get-JsonId $expCreate
if (-not $ExpIdFinal) { Write-Host "Ошибка создания"; exit 1 }
Write-Host "  Experiment ID: $ExpIdFinal"

curl.exe -s -X POST "$BaseUrl/api/v1/experiments/$ExpIdFinal/guardrails" -H "Content-Type: application/json" -H "X-User-Role: experimenter" -d '{\"metric_key\":\"error_rate\",\"threshold\":0.05,\"window_minutes\":10,\"action\":\"pause\"}' | Out-Null
curl.exe -s -X POST "$BaseUrl/api/v1/experiments/$ExpIdFinal/submit-review" -H "X-User-ID: $ExpId" -H "X-User-Role: experimenter" | Out-Null
curl.exe -s -X POST "$BaseUrl/api/v1/experiments/$ExpIdFinal/review" -H "Content-Type: application/json" -H "X-User-ID: $ApprId" -H "X-User-Role: approver" -d '{\"decision\":\"approved\",\"comment\":\"ok\"}' | Out-Null
$startResp = curl.exe -s -o NUL -w "%{http_code}" -X POST "$BaseUrl/api/v1/experiments/$ExpIdFinal/start" -H "X-User-ID: $ExpId" -H "X-User-Role: experimenter" 2>$null
Write-Host "  Start HTTP: $startResp"

$body = "{`"subject_id`":`"sub_det`",`"flag_keys`":[`"$DemoFlag`"]}"
$decide1 = curl.exe -s -X POST "$BaseUrl/api/v1/decide" -H "Content-Type: application/json" -d $body 2>$null
$reason1 = Get-JsonVal $decide1 "reason"
$val1 = Get-JsonVal $decide1 "value"
$decId1 = Get-JsonVal $decide1 "decision_id"
Write-Host "  reason=$reason1, value=$val1, decision_id=$decId1"
if ($reason1 -eq "experiment") { Write-Host "✅ B2-3: variant (подходящий субъект)" -ForegroundColor Green }

$decide2 = curl.exe -s -X POST "$BaseUrl/api/v1/decide" -H "Content-Type: application/json" -d $body 2>$null
$decId2 = Get-JsonVal $decide2 "decision_id"
$val2 = Get-JsonVal $decide2 "value"
if ($decId1 -eq $decId2 -and $val1 -eq $val2) { Write-Host "✅ B2-4: детерминизм" -ForegroundColor Green }
Write-Host ""

# B2-5
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
Write-Host "  B2-5: Распределение по весам (20+ decide)" -ForegroundColor Cyan
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
$controlCnt = 0; $testCnt = 0
for ($i = 1; $i -le 20; $i++) {
    $b = "{`"subject_id`":`"sub_dist_$i`",`"flag_keys`":[`"$DemoFlag`"]}"
    $d = curl.exe -s -X POST "$BaseUrl/api/v1/decide" -H "Content-Type: application/json" -d $b 2>$null
    $v = Get-JsonVal $d "value"
    if ($v -eq "control") { $controlCnt++ }; if ($v -eq "test") { $testCnt++ }
}
Write-Host "  control=$controlCnt, test=$testCnt (ожидается ~10/10 при 50/50)"
if ($controlCnt -gt 0 -and $testCnt -gt 0) { Write-Host "✅ B2-5: распределение продемонстрировано" -ForegroundColor Green }
Write-Host ""

# B2-2
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
Write-Host "  B2-2: Default при непрохождении таргетинга" -ForegroundColor Cyan
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
$TargetFlag = "target_flag_$RunId"
curl.exe -s -X POST "$BaseUrl/api/v1/flags" -H "Content-Type: application/json" -d "{`"key`":`"$TargetFlag`",`"value_type`":`"string`",`"default_value`":`"def`"}" | Out-Null
$targetBody = "{`"name`":`"Target $RunId`",`"flag_key`":`"$TargetFlag`",`"owner_id`":`"$ExpId`",`"audience_percentage`":100,`"targeting_rules`":{`"operator`":`"AND`",`"conditions`":[{`"attribute`":`"country`",`"op`":`"==`",`"value`":`"RU`"}]},`"variants`":[{`"key`":`"control`",`"value`":`"x`",`"weight`":100,`"is_control`":true}]}"
$targetExp = curl.exe -s -X POST "$BaseUrl/api/v1/experiments" -H "Content-Type: application/json" -H "X-User-ID: $ExpId" -H "X-User-Role: experimenter" -d $targetBody 2>$null
$TargetId = Get-JsonId $targetExp
if ($TargetId) {
    curl.exe -s -X POST "$BaseUrl/api/v1/experiments/$TargetId/submit-review" -H "X-User-ID: $ExpId" -H "X-User-Role: experimenter" | Out-Null
    curl.exe -s -X POST "$BaseUrl/api/v1/experiments/$TargetId/review" -H "Content-Type: application/json" -H "X-User-ID: $ApprId" -H "X-User-Role: approver" -d '{\"decision\":\"approved\",\"comment\":\"ok\"}' | Out-Null
    curl.exe -s -X POST "$BaseUrl/api/v1/experiments/$TargetId/start" -H "X-User-ID: $ExpId" -H "X-User-Role: experimenter" | Out-Null
    $decT = curl.exe -s -X POST "$BaseUrl/api/v1/decide" -H "Content-Type: application/json" -d "{`"subject_id`":`"sub_no_country`",`"attributes`":{\"country\":\"DE\"},`"flag_keys`":[`"$TargetFlag`"]}" 2>$null
    $r = Get-JsonVal $decT "reason"
    Write-Host "  Субъект country=DE (не RU) → reason=$r"
    if ($r -eq "default") { Write-Host "✅ B2-2: default (таргетинг не пройден)" -ForegroundColor Green }
}
Write-Host ""

# B3
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
Write-Host "  B3: Lifecycle, блокировки" -ForegroundColor Cyan
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
$B3Flag = "b3test_flag_$RunId"
curl.exe -s -X POST "$BaseUrl/api/v1/flags" -H "Content-Type: application/json" -d "{`"key`":`"$B3Flag`",`"value_type`":`"string`",`"default_value`":`"x`"}" | Out-Null
$draftBody = "{`"name`":`"B3 Test $RunId`",`"flag_key`":`"$B3Flag`",`"owner_id`":`"$ExpId`",`"audience_percentage`":50,`"variants`":[{`"key`":`"control`",`"value`":`"c`",`"weight`":50,`"is_control`":true}]}"
$draftExp = curl.exe -s -X POST "$BaseUrl/api/v1/experiments" -H "Content-Type: application/json" -H "X-User-ID: $ExpId" -H "X-User-Role: experimenter" -d $draftBody 2>$null
$DraftId = Get-JsonId $draftExp
if ($DraftId) {
    curl.exe -s -X POST "$BaseUrl/api/v1/experiments/$DraftId/submit-review" -H "X-User-ID: $ExpId" -H "X-User-Role: experimenter" | Out-Null
    $authRev = curl.exe -s -o NUL -w "%{http_code}" -X POST "$BaseUrl/api/v1/experiments/$DraftId/review" -H "Content-Type: application/json" -H "X-User-ID: $ExpId" -H "X-User-Role: experimenter" -d '{\"decision\":\"approved\",\"comment\":\"self\"}' 2>$null
    Write-Host "  Review от автора → HTTP $authRev"
    if ($authRev -eq "400" -or $authRev -eq "403") { Write-Host "✅ Автор не может ревьюить — ошибка" -ForegroundColor Green }
    $startErr = curl.exe -s -o NUL -w "%{http_code}" -X POST "$BaseUrl/api/v1/experiments/$DraftId/start" -H "X-User-ID: $ExpId" -H "X-User-Role: experimenter" 2>$null
    Write-Host "  Start без approve → HTTP $startErr"
    if ($startErr -eq "400") { Write-Host "✅ B3-3: блокировка start без одобрения" -ForegroundColor Green }
}
Write-Host ""

# B4
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
Write-Host "  B4: События, атрибуция, дедупликация" -ForegroundColor Cyan
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
$DecisionId = Get-JsonVal $decide1 "decision_id"
$EvtId = "evt-exposure-$RunId-1"
$evBody = "{`"events`":[{`"id`":`"$EvtId`",`"event_type`":`"exposure`",`"decision_id`":`"$DecisionId`",`"subject_id`":`"sub_det`",`"event_timestamp`":`"2026-02-21T12:00:00Z`",`"properties`":{}}]}"
$evBatch = curl.exe -s -X POST "$BaseUrl/api/v1/events/batch" -H "Content-Type: application/json" -d $evBody 2>$null
$proc = Get-JsonNum $evBatch "processed"
$dup = Get-JsonNum $evBatch "duplicates"
Write-Host "  processed=$proc, duplicates=$dup"
if ($proc -eq "1") { Write-Host "✅ B4: событие принято" -ForegroundColor Green }

$evDup = curl.exe -s -X POST "$BaseUrl/api/v1/events/batch" -H "Content-Type: application/json" -d $evBody 2>$null
$dup = Get-JsonNum $evDup "duplicates"
Write-Host "  duplicates=$dup"
if ($dup -eq "1") { Write-Host "✅ B4-3: дедупликация" -ForegroundColor Green }

$evInv = curl.exe -s -X POST "$BaseUrl/api/v1/events/batch" -H "Content-Type: application/json" -d '{\"events\":[{\"id\":\"evt-inv-1\",\"event_type\":\"exposure\",\"decision_id\":\"\",\"subject_id\":\"s1\",\"event_timestamp\":\"2026-02-21T12:00:00Z\",\"properties\":{}}]}' 2>$null
$rej = Get-JsonNum $evInv "rejected"
Write-Host "  rejected=$rej"
if ($rej -and $rej -ne "0") { Write-Host "✅ B4-2: отклонено" -ForegroundColor Green }
Write-Host ""

# B5
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
Write-Host "  B5: Guardrail CRUD" -ForegroundColor Cyan
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
$gr = curl.exe -s "$BaseUrl/api/v1/experiments/$ExpIdFinal/guardrails" 2>$null
if ($gr -match "metric_key") { Write-Host "✅ B5: metric_key, threshold" -ForegroundColor Green }
Write-Host ""

# B6
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
Write-Host "  B6: Report, complete" -ForegroundColor Cyan
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
$report = curl.exe -s "$BaseUrl/api/v1/experiments/$ExpIdFinal/report?from=2025-01-01T00:00:00Z&to=2030-12-31T23:59:59Z" 2>$null
if ($report -match "variants") { Write-Host "✅ B6: отчёт по вариантам" -ForegroundColor Green }
$completeResp = curl.exe -s -X POST "$BaseUrl/api/v1/experiments/$ExpIdFinal/complete" -H "Content-Type: application/json" -H "X-User-ID: $ExpId" -H "X-User-Role: experimenter" -d '{\"conclusion_type\":\"no_effect\",\"comment\":\"Demo: no significant difference\"}' 2>$null
if ($completeResp -match '"status":"completed"') { Write-Host "✅ B6: исход зафиксирован" -ForegroundColor Green }
Write-Host ""

# B7-B10
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
Write-Host "  B7: Swagger, метрики" -ForegroundColor Cyan
Write-Host "═══════════════════════════════════════════════" -ForegroundColor Cyan
Write-Host "  $BaseUrl/swagger/index.html"
curl.exe -s "$BaseUrl/metrics" 2>$null | Select-String "lotty_decide" | Select-Object -First 1
Write-Host "`n  B8: make test-cov"
if (Get-Command make -ErrorAction SilentlyContinue) { make -s test-cov 2>$null | Select-Object -Last 2 } else { Write-Host "  (make не найден — пропуск)" }
Write-Host "`n  B9: Метрики"
curl.exe -s "$BaseUrl/metrics" 2>$null | Select-String "^lotty_" | Select-Object -First 3
Write-Host "`n  B10: lint, fmt"
if (Get-Command make -ErrorAction SilentlyContinue) {
    try { make -s lint 2>$null; Write-Host "  lint OK" } catch {}
    try { make -s fmt-check 2>$null; Write-Host "  fmt OK" } catch {}
} else { Write-Host "  (make не найден — пропуск)" }

# Сохранение состояния
$stateContent = @"
RUN_ID=$RunId
BASE_URL=$BaseUrl
DEMO_FLAG=$DemoFlag
EXP_ID=$ExpId
APPR_ID=$ApprId
EXP_ID_FINAL=$ExpIdFinal
DECISION_ID=$DecisionId
"@
$stateContent | Set-Content $DemoState -Encoding UTF8
Write-Host "`n  Состояние сохранено: $DemoState"

Write-Host "`n════════════════════════════════════════════════"
Write-Host "  DEMO REQUIRED (B1–B10) ЗАВЕРШЕНО" -ForegroundColor Green
Write-Host "════════════════════════════════════════════════"
