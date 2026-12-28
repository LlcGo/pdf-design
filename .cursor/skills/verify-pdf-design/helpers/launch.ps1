# Launch an isolated pdf-design verify instance on :18080.
# Usage (from repo root): powershell -File .cursor/skills/verify-pdf-design/helpers/launch.ps1
$ErrorActionPreference = "Stop"
$Root = (Resolve-Path (Join-Path $PSScriptRoot "..\..\..\..")).Path
$SkillDir = Join-Path $Root ".cursor\skills\verify-pdf-design"
$RunDir = Join-Path $SkillDir "run"
$PidFile = Join-Path $RunDir "server.pid"
$LogFile = Join-Path $RunDir "server.log"
$VerifyCfg = Join-Path $Root "config\config.verify.yaml"
$Port = 18080
$Base = "http://127.0.0.1:$Port"

New-Item -ItemType Directory -Force -Path $RunDir | Out-Null

function Test-PortListen([int]$p) {
  return [bool](Get-NetTCPConnection -LocalPort $p -State Listen -ErrorAction SilentlyContinue)
}

if (Test-Path $PidFile) {
  $old = Get-Content $PidFile -ErrorAction SilentlyContinue | Select-Object -First 1
  if ($old -and (Get-Process -Id $old -ErrorAction SilentlyContinue)) {
    Write-Host "VERIFY_ALREADY_RUNNING pid=$old base=$Base"
    exit 0
  }
  Remove-Item $PidFile -Force -ErrorAction SilentlyContinue
}

if (Test-PortListen $Port) {
  Write-Error "Port $Port is already in use by another process. Refuse to double-drive. Free it or stop that listener first."
  exit 2
}

$srcCfg = Join-Path $Root "config\config.yaml"
if (-not (Test-Path $srcCfg)) { $srcCfg = Join-Path $Root "config\config.example.yaml" }
if (-not (Test-Path $srcCfg)) {
  Write-Error "Missing config/config.yaml (or config.example.yaml). Copy example and set MySQL."
  exit 3
}
$y = Get-Content $srcCfg -Raw
if ($y -match 'addr:') {
  $y = $y -replace 'addr:\s*"[^"]+"', 'addr: ":18080"'
} else {
  $y = "server:`n  addr: `":18080`"`n`n" + $y
}
Set-Content -Path $VerifyCfg -Value $y -NoNewline

$exe = Join-Path $Root "bin\pdf-design.exe"
Push-Location $Root
try {
  & go build -o $exe .
  if ($LASTEXITCODE -ne 0) { throw "go build failed" }
} finally {
  Pop-Location
}

$proc = Start-Process -FilePath $exe -ArgumentList "-config",$VerifyCfg -WorkingDirectory $Root -RedirectStandardOutput $LogFile -RedirectStandardError $LogFile -PassThru -WindowStyle Hidden
Set-Content -Path $PidFile -Value $proc.Id

$deadline = (Get-Date).AddSeconds(30)
$ready = $false
while ((Get-Date) -lt $deadline) {
  if ($proc.HasExited) {
    Write-Error "Server exited early. See $LogFile"
    exit 4
  }
  try {
    $h = Invoke-RestMethod -Uri "$Base/healthz" -TimeoutSec 2
    if ($h.ok -eq $true -and $h.mysql -eq $true -and $h.service -eq "pdf-design") {
      $ready = $true
      break
    }
  } catch {
    Start-Sleep -Milliseconds 400
  }
}

if (-not $ready) {
  Write-Error "Timed out waiting for usable healthz at $Base/healthz (mysql must be ok). Log: $LogFile"
  exit 5
}

Write-Host "VERIFY_LAUNCHED pid=$($proc.Id) base=$Base healthz=ok"
exit 0
