# Run asv against the real user profile. Tool directories are writable so
# restore can add a new session file. The archive is live-archive/.
param(
  [string]$Json,
  [Parameter(ValueFromRemainingArguments = $true)]
  [string[]]$AsvArgs
)
$ErrorActionPreference = "Stop"
$commands = @("init", "scan", "doctor", "search", "show", "restore", "ui", "mcp", "schedule", "version", "--version", "--help")
if (-not $AsvArgs -and $commands -contains $Json) {
  $AsvArgs = @($Json)
  $Json = ""
}
$Repo = "D:\repos\agent-session-vault"
$Archive = Join-Path $Repo "live-archive"
$ProfileDir = $env:USERPROFILE
New-Item -ItemType Directory -Force -Path $Archive | Out-Null
$bin = Join-Path $Archive "asv"
if (-not (Test-Path $bin)) {
  docker run --rm `
    -v "${Repo}:/src" `
    -v "${Archive}:/archive" `
    -w /src `
    -e GOTOOLCHAIN=local `
    -e GOPROXY=https://goproxy.cn,direct `
    -e GOSUMDB=off `
    golang:1.25-bookworm `
    go build -o /archive/asv ./cmd/asv
  if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
  docker run --rm -v "${Archive}:/archive" golang:1.25-bookworm chmod +x /archive/asv
}
$run = @(
  "run", "--rm", "--network", "none",
  "-v", "${ProfileDir}:/home/asv",
  "-v", "D:\Software\Cursor-Roaming:/home/asv/AppData/Roaming/Cursor",
  "-v", "${Archive}:/archive",
  "-e", "HOME=/home/asv",
  "-e", "USERPROFILE=/home/asv",
  "-e", "APPDATA=/home/asv/AppData/Roaming",
  "-e", "CLAUDE_CONFIG_DIR=",
  "-e", "CODEX_HOME=",
  "-e", "ASV_HOME=/archive",
  "--entrypoint", "/archive/asv",
  "golang:1.25-bookworm"
)
if ($AsvArgs) { $run += $AsvArgs }
if ($Json) {
  $run = @($run[0], "-i") + $run[1..($run.Length - 1)]
  $Json | docker @run
} else {
  docker @run
}
exit $LASTEXITCODE
