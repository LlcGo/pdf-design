# Tear down only the verify instance started by launch.ps1. Keeps artifacts/.
# Usage: powershell -File .cursor/skills/verify-pdf-design/helpers/cleanup.ps1
$ErrorActionPreference = "Continue"
$Root = (Resolve-Path (Join-Path $PSScriptRoot "..\..\..\..")).Path
$SkillDir = Join-Path $Root ".cursor\skills\verify-pdf-design"
$PidFile = Join-Path $SkillDir "run\server.pid"
$Port = 18080

if (-not (Test-Path $PidFile)) {
  Write-Host "CLEANUP_NOTHING: no server.pid"
  exit 0
}

$pidVal = (Get-Content $PidFile | Select-Object -First 1).Trim()
if (-not $pidVal) {
  Remove-Item $PidFile -Force -ErrorAction SilentlyContinue
  Write-Host "CLEANUP_NOTHING: empty pid file"
  exit 0
}

$owner = Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue | Select-Object -First 1 -ExpandProperty OwningProcess
if ($owner -and ([string]$owner -ne [string]$pidVal)) {
  Write-Host "CLEANUP_REFUSE: :$Port owned by $owner, not verify pid $pidVal — not killing"
  exit 2
}

$proc = Get-Process -Id $pidVal -ErrorAction SilentlyContinue
if ($proc) {
  Stop-Process -Id $pidVal -Force -ErrorAction SilentlyContinue
  Start-Sleep -Milliseconds 500
  Write-Host "CLEANUP_KILLED pid=$pidVal"
} else {
  Write-Host "CLEANUP_ALREADY_DEAD pid=$pidVal"
}

Remove-Item $PidFile -Force -ErrorAction SilentlyContinue
# Keep artifacts/ and server.log for evidence; only drop pid
Write-Host "CLEANUP_DONE artifacts preserved under .cursor/skills/verify-pdf-design/artifacts/"
exit 0
