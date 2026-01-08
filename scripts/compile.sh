#!/bin/bash
# 컨트랙트 컴파일 및 Go 바인딩 생성

set -e

# 경로 설정
ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
CONTRACTS_DIR="$ROOT_DIR/contracts"
BUILD_DIR="$ROOT_DIR/build"
GO_BINDINGS_DIR="$ROOT_DIR/backend/internal/contracts"

echo "═══════════════════════════════════════════════════════════════════"
echo "                    컨트랙트 컴파일 시작"
echo "═══════════════════════════════════════════════════════════════════"
echo ""
echo "Root: $ROOT_DIR"
echo ""

# 디렉토리 생성
mkdir -p "$BUILD_DIR"
mkdir -p "$GO_BINDINGS_DIR"

# Solidity 컴파일
echo "[1/2] Solidity 컴파일 (solc)"
echo "───────────────────────────────────────────────────────────────────"

solc --abi --bin --overwrite --optimize \
    --base-path "$CONTRACTS_DIR" \
    -o "$BUILD_DIR" \
    "$CONTRACTS_DIR/Campaign.sol" \
    "$CONTRACTS_DIR/CampaignFactory.sol"

echo "  ✓ Campaign.abi / Campaign.bin"
echo "  ✓ CampaignFactory.abi / CampaignFactory.bin"
echo ""

# Go 바인딩 생성
echo "[2/2] Go 바인딩 생성 (abigen)"
echo "───────────────────────────────────────────────────────────────────"

# Campaign
abigen --abi="$BUILD_DIR/Campaign.abi" \
       --bin="$BUILD_DIR/Campaign.bin" \
       --pkg=contracts \
       --type=Campaign \
       --out="$GO_BINDINGS_DIR/campaign.go"
echo "  ✓ campaign.go"

# CampaignFactory
abigen --abi="$BUILD_DIR/CampaignFactory.abi" \
       --bin="$BUILD_DIR/CampaignFactory.bin" \
       --pkg=contracts \
       --type=CampaignFactory \
       --out="$GO_BINDINGS_DIR/campaign_factory.go"
echo "  ✓ campaign_factory.go"

echo ""
echo "═══════════════════════════════════════════════════════════════════"
echo "                         컴파일 완료!"
echo "═══════════════════════════════════════════════════════════════════"
echo ""
echo "  ABI/BIN: $BUILD_DIR"
echo "  Go 바인딩: $GO_BINDINGS_DIR"
echo ""
