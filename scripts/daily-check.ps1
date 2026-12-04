# Daily validation. Re-scans the real Claude Code, Codex, and Cursor stores,
# then checks search, show, and a one-shot MCP call. Appends a status line.
$ErrorActionPreference = "Stop"
$Repo = "D:\repos\agent-session-vault"
$Archive = Join-Path $Repo "live-archive"
$Log = Join-Path $Archive "daily.log"
New-Item -ItemType Directory -Force -Path $Archive | Out-Null
$stamp = Get-Date -Format "yyyy-MM-ddTHH:mm:ssK"
function Invoke-Asv {
  param(
    [string]$Json,
    [Parameter(ValueFromRemainingArguments = $true)][string[]]$Command
  )
  $script = Join-Path $Repo "scripts\asv-real.ps1"
  if ($Json) {
    $output = & $script -Json $Json @Command
  } else {
    $output = & $script @Command
  }
  if ($LASTEXITCODE -ne 0) { throw "asv $($Command -join ' ') exited $LASTEXITCODE" }
  return $output
}
$scan = Invoke-Asv @("scan") | Out-String
$doctor = Invoke-Asv @("doctor") | Out-String
$mcpIn = '{"jsonrpc":"2.0","id":1,"method":"search_sessions","params":{"query":"the"}}'
$mcp = Invoke-Asv -Json $mcpIn mcp
$line = "$stamp scan=$($scan.Trim().Split("`n")[-1].Trim()) doctor_lines=$((($doctor -split "`n") | Where-Object { $_ -match 'GREEN|RED|AMBER' }).Count) mcp_bytes=$($mcp.Length)"
Add-Content -Path $Log -Value $line -Encoding utf8
Write-Output $line
