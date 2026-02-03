@echo off
REM Build script for Random User API Test Automation
REM This script compiles the Go application for Windows

echo ================================================================================
echo Building Random User API Test Automation
echo ================================================================================
echo.

REM Check if Go is installed
where go >nul 2>&1
if %ERRORLEVEL% NEQ 0 (
    echo ERROR: Go is not installed or not in PATH
    echo Please install Go from https://golang.org/dl/
    exit /b 1
)

echo Checking Go version...
go version
echo.

REM Set output binary name
set BINARY_NAME=random-user-automation.exe

echo Building %BINARY_NAME%...
go build -o %BINARY_NAME% main.go

if %ERRORLEVEL% EQU 0 (
    echo.
    echo ================================================================================
    echo Build successful!
    echo ================================================================================
    echo Binary created: %BINARY_NAME%
    echo.
    echo To run the application:
    echo   %BINARY_NAME% input\gemini-vallauri-random-user.csv
    echo   %BINARY_NAME% --help
    echo.
) else (
    echo.
    echo ================================================================================
    echo Build failed!
    echo ================================================================================
    exit /b 1
)
