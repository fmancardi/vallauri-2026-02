# Build script for Random User API Test Automation
# PowerShell script to compile the Go application for Windows

Write-Host "================================================================================" -ForegroundColor Cyan
Write-Host "Building Random User API Test Automation" -ForegroundColor Cyan
Write-Host "================================================================================" -ForegroundColor Cyan
Write-Host ""

# Check if Go is installed
$goInstalled = Get-Command go -ErrorAction SilentlyContinue
if (-not $goInstalled) {
    Write-Host "ERROR: Go is not installed or not in PATH" -ForegroundColor Red
    Write-Host "Please install Go from https://golang.org/dl/" -ForegroundColor Red
    exit 1
}

Write-Host "Checking Go version..." -ForegroundColor Yellow
go version
Write-Host ""

# Set output binary name
$binaryName = "random-user-automation.exe"

Write-Host "Building $binaryName..." -ForegroundColor Yellow
go build -o $binaryName main.go

if ($LASTEXITCODE -eq 0) {
    Write-Host ""
    Write-Host "================================================================================" -ForegroundColor Green
    Write-Host "Build successful!" -ForegroundColor Green
    Write-Host "================================================================================" -ForegroundColor Green
    Write-Host "Binary created: $binaryName" -ForegroundColor Green
    Write-Host ""
    Write-Host "To run the application:" -ForegroundColor Yellow
    Write-Host "  .\$binaryName input\gemini-vallauri-random-user.csv" -ForegroundColor White
    Write-Host "  .\$binaryName --help" -ForegroundColor White
    Write-Host ""
} else {
    Write-Host ""
    Write-Host "================================================================================" -ForegroundColor Red
    Write-Host "Build failed!" -ForegroundColor Red
    Write-Host "================================================================================" -ForegroundColor Red
    exit 1
}
