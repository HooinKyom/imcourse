param(
  [string]$OutDir = "gen"
)

$ErrorActionPreference = "Stop"

Write-Host "Generating gRPC stubs into $OutDir"
Write-Host "Prerequisites:"
Write-Host "  1. protoc"
Write-Host "  2. protoc-gen-go"
Write-Host "  3. protoc-gen-go-grpc"

protoc `
  --proto_path=proto `
  --go_out=$OutDir `
  --go_opt=paths=source_relative `
  --go-grpc_out=$OutDir `
  --go-grpc_opt=paths=source_relative `
  proto/im/v1/*.proto
