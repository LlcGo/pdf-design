# Read-only: is the verify instance worth driving?
# Usage: powershell -File .cursor/skills/verify-pdf-design/helpers/doctor.ps1
$ErrorActionPreference = "Continue"
$Root = (Resolve-Path (Join-Path $PSScriptRoot "..\..\..\..")).Path
$SkillDir = Join-Path $Root ".cursor\skills\verify-pdf-design"
$PidFile = Join-Path $SkillDir "run\server.pid"
$Port = 18080
$Base = "http://127.0.0.1:$Port"
$ok = $true

function Fail([string]$m) { Write-Host "DOCTOR_FAIL: $m"; $script:ok = $false }

$pidVal = $null
if (Test-Path $PidFile) {
  $pidVal = (Get-Content $PidFile | Select-Object -First 1).Trim()
} else {
  Fail "missing run/server.pid (launch verify instance first)"
}

if ($pidVal) {
  $p = Get-Process -Id $pidVal -ErrorAction SilentlyContinue
  if (-not $p) { Fail "pid $pidVal from server.pid is not running" }
  else { Write-Host "process: running pid=$pidVal name=$($p.ProcessName)" }
}

$owner = Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue | Select-Object -First 1 -ExpandProperty OwningProcess
if (-not $owner) {
  Fail "nothing listening on :$Port"
} elseif ($pidVal -and ([string]$owner -ne [string]$pidVal)) {
  Fail "port :$Port owned by pid=$owner but server.pid=$pidVal (refuse foreign instance)"
} else {
  Write-Host "port: :$Port owned by pid=$owner"
}

try {
  $h = Invoke-RestMethod -Uri "$Base/healthz" -TimeoutSec 3
  Write-Host ("healthz: " + ($h | ConvertTo-Json -Compress))
  if ($h.service -ne "pdf-design") { Fail "healthz.service != pdf-design" }
  if ($h.ok -ne $true) { Fail "healthz.ok != true" }
  if ($h.mysql -ne $true) { Fail "healthz.mysql != true (DB not ready)" }
} catch {
  Fail "healthz request failed: $($_.Exception.Message)"
}

try {
  $r = Invoke-WebRequest -UseBasicParsing -Uri "$Base/" -TimeoutSec 3
  if ($r.StatusCode -ne 200) { Fail "GET / status $($r.StatusCode)" }
  if ($r.Content -notmatch "layui-layout-admin|pdf-design") { Fail "GET / body missing admin shell markers" }
  else { Write-Host "admin: GET / 200 with shell markers" }
} catch {
  Fail "GET / failed: $($_.Exception.Message)"
}

if ($ok) {
  Write-Host "DOCTOR_OK base=$Base"
  exit 0
}
Write-Host "DOCTOR_NOT_OK"
exit 1
