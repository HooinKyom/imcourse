param(
  [Parameter(Mandatory = $true)]
  [ValidateSet("auth", "sync", "realtime", "chat", "all")]
  [string]$Task
)

$ErrorActionPreference = "Stop"

switch ($Task) {
  "auth" { go test ./internal/auth }
  "sync" { go test ./internal/sync }
  "realtime" { go test ./internal/realtime }
  "chat" { go test ./internal/chat }
  "all" { go test ./... }
}
