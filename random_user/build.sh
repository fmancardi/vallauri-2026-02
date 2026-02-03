#!/bin/bash
# Build script for Random User API Test Automation
# Cross-platform shell script to compile the Go application

echo "================================================================================"
echo "Building Random User API Test Automation"
echo "================================================================================"
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "ERROR: Go is not installed or not in PATH"
    echo "Please install Go from https://golang.org/dl/"
    exit 1
fi

echo "Checking Go version..."
go version
echo ""

# Determine OS and set binary name
OS="$(uname -s)"
case "${OS}" in
    Linux*)     BINARY_NAME="random-user-automation" ;;
    Darwin*)    BINARY_NAME="random-user-automation" ;;
    CYGWIN*)    BINARY_NAME="random-user-automation.exe" ;;
    MINGW*)     BINARY_NAME="random-user-automation.exe" ;;
    MSYS*)      BINARY_NAME="random-user-automation.exe" ;;
    *)          BINARY_NAME="random-user-automation" ;;
esac

echo "Building $BINARY_NAME..."
go build -o "$BINARY_NAME" main.go

if [ $? -eq 0 ]; then
    echo ""
    echo "================================================================================"
    echo "Build successful!"
    echo "================================================================================"
    echo "Binary created: $BINARY_NAME"
    echo ""
    echo "To run the application:"
    echo "  ./$BINARY_NAME input/gemini-vallauri-random-user.csv"
    echo "  ./$BINARY_NAME --help"
    echo ""
else
    echo ""
    echo "================================================================================"
    echo "Build failed!"
    echo "================================================================================"
    exit 1
fi
