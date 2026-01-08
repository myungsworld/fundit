#!/bin/bash
set -e

BUILD_DIR="./build"
FRONTEND_ABI_DIR="./frontend/src/lib/contracts/abi"

echo "Syncing ABI files to frontend..."

mkdir -p "$FRONTEND_ABI_DIR"

# Copy ABI files
for abi_file in "$BUILD_DIR"/*.abi; do
    if [ -f "$abi_file" ]; then
        filename=$(basename "$abi_file" .abi)
        cp "$abi_file" "$FRONTEND_ABI_DIR/${filename}.json"
        echo "  Copied: $filename.json"
    fi
done

echo "ABI sync complete!"
