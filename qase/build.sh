#!/bin/bash

# Build script for Qase Test Case Creator
# Supports Linux and macOS

echo "========================================"
echo "Building Qase Test Case Creator"
echo "========================================"
echo ""

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Detect OS
OS=$(uname -s)
ARCH=$(uname -m)

echo -e "${BLUE}Detected OS:${NC} $OS"
echo -e "${BLUE}Architecture:${NC} $ARCH"
echo ""

# Download dependencies
echo -e "${BLUE}Downloading dependencies...${NC}"
go mod download
if [ $? -ne 0 ]; then
    echo -e "${RED}Failed to download dependencies${NC}"
    exit 1
fi
echo -e "${GREEN}✓ Dependencies downloaded${NC}"
echo ""

# Build for current platform
echo -e "${BLUE}Building for current platform...${NC}"

if [ "$OS" = "Darwin" ]; then
    # macOS
    if [ "$ARCH" = "arm64" ]; then
        OUTPUT="qase-test-creator-macos-arm64"
    else
        OUTPUT="qase-test-creator-macos-amd64"
    fi
elif [ "$OS" = "Linux" ]; then
    # Linux
    OUTPUT="qase-test-creator-linux-amd64"
else
    # Other Unix-like
    OUTPUT="qase-test-creator"
fi

go build -o "$OUTPUT"

if [ $? -eq 0 ]; then
    echo -e "${GREEN}✓ Build successful!${NC}"
    echo ""
    echo -e "${GREEN}Executable:${NC} $OUTPUT"
    
    # Make executable
    chmod +x "$OUTPUT"
    
    # Show file size
    SIZE=$(ls -lh "$OUTPUT" | awk '{print $5}')
    echo -e "${GREEN}Size:${NC} $SIZE"
    echo ""
    
    echo "========================================"
    echo -e "${GREEN}Build Complete!${NC}"
    echo "========================================"
    echo ""
    echo "Usage examples:"
    echo "  # Generate template"
    echo "  ./$OUTPUT -create-template template.xlsx"
    echo ""
    echo "  # Import from Excel"
    echo "  ./$OUTPUT -token YOUR_TOKEN -project CODE -file tests.xlsx"
    echo ""
else
    echo -e "${RED}✗ Build failed${NC}"
    exit 1
fi
