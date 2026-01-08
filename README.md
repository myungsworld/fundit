# Fundit (펀딧)

블록체인 기반 크라우드펀딩 플랫폼

## 개요

투명하고 신뢰할 수 있는 크라우드펀딩 플랫폼입니다.
- 모든 자금 흐름이 블록체인에 기록됨
- 스마트 컨트랙트로 자동 실행 (목표 달성 시 출금, 실패 시 환불)
- 중개자 없이 직접 후원

## 기술 스택

| 영역 | 기술 |
|------|------|
| Smart Contract | Solidity 0.8.x |
| Backend | Go + Gin |
| Frontend | Next.js 16 + TypeScript + Tailwind CSS |
| Blockchain | Ethereum (Sepolia → Mainnet) |
| Web3 | wagmi + viem |
| Deploy | Docker Compose |

## 프로젝트 구조

```
fundit/
├── contracts/                    # Solidity 스마트 컨트랙트
│   ├── Campaign.sol             # 개별 캠페인
│   └── CampaignFactory.sol      # 캠페인 생성 팩토리
│
├── backend/                      # Go 백엔드
│   ├── cmd/
│   │   ├── api/                 # API 서버
│   │   └── deploy/              # 컨트랙트 배포 CLI
│   ├── internal/
│   │   ├── config/              # 설정 관리
│   │   ├── blockchain/          # Ethereum 클라이언트
│   │   ├── contracts/           # Go 바인딩 (자동 생성)
│   │   ├── handlers/            # HTTP 핸들러
│   │   ├── services/            # 비즈니스 로직
│   │   └── types/               # DTO
│   ├── config/                  # 환경별 설정
│   │   ├── local.yaml
│   │   ├── sepolia.yaml
│   │   └── mainnet.yaml
│   └── Dockerfile
│
├── frontend/                     # Next.js 프론트엔드
│   ├── src/
│   │   ├── app/                 # App Router 페이지
│   │   ├── components/          # UI 컴포넌트
│   │   ├── hooks/               # 커스텀 훅 (wagmi)
│   │   ├── lib/                 # 유틸리티, 컨트랙트 ABI
│   │   ├── providers/           # Context Provider
│   │   └── types/               # TypeScript 타입
│   └── Dockerfile
│
├── deployments/                  # 배포 정보 (네트워크별)
│   ├── local/
│   ├── sepolia/
│   └── mainnet/
│
├── scripts/                      # 스크립트
│   ├── compile.sh               # 컨트랙트 컴파일
│   ├── deploy.sh                # 배포 스크립트
│   └── sync-abi.sh              # ABI 동기화
│
├── docker-compose.yml            # 로컬 개발
├── docker-compose.sepolia.yml    # 테스트넷
├── docker-compose.mainnet.yml    # 프로덕션
└── Makefile                      # 빌드 자동화
```

## 핵심 기능

### Phase 1: MVP
- [x] 캠페인 생성 (목표 금액, 마감일)
- [x] 후원하기 (ETH 전송)
- [x] 목표 달성 시 출금
- [x] 목표 미달 시 환불

### Phase 2: 고급 기능
- [ ] 마일스톤 기반 출금
- [ ] 후원자 투표
- [ ] NFT 리워드

### Phase 3: 플랫폼
- [x] 웹 UI
- [x] 다중 캠페인 관리
- [ ] 검색/필터

## 실행 방법

### 사전 요구사항

- Go 1.23+
- Node.js 20+
- Docker & Docker Compose
- solc (Solidity 컴파일러)
- abigen (Go 바인딩 생성)

### 로컬 개발 환경

```bash
# Docker로 전체 환경 실행 (Anvil 로컬 노드 포함)
make dev

# 또는 개별 실행
# 1. 백엔드 실행
cd backend && go run ./cmd/api -env=local

# 2. 프론트엔드 실행
cd frontend && npm run dev
```

### 컨트랙트 배포

```bash
# 컨트랙트 컴파일
make compile

# Sepolia 테스트넷 배포
PRIVATE_KEY=your_private_key make deploy-sepolia

# 로컬 노드 배포
make deploy-local
```

### 주요 Makefile 명령어

```bash
make help           # 도움말
make compile        # 컨트랙트 컴파일
make build          # Go 백엔드 빌드
make dev            # Docker로 로컬 환경 실행
make deploy-sepolia # Sepolia에 컨트랙트 배포
make test           # 테스트 실행
make clean          # 빌드 결과물 정리
```

## API 엔드포인트

| Method | Endpoint | 설명 |
|--------|----------|------|
| GET | `/health` | 헬스 체크 |
| GET | `/api/v1/campaigns` | 캠페인 목록 (페이징: offset, limit) |
| GET | `/api/v1/campaigns/:address` | 캠페인 상세 정보 |
| GET | `/api/v1/campaigns/:address/summary` | 캠페인 요약 |
| GET | `/api/v1/campaigns/creator/:creator` | 생성자별 캠페인 목록 |
| GET | `/api/v1/factory` | Factory 정보 |

## 환경 설정

### Backend (.env)

```bash
# 환경 변수 또는 config/*.yaml 사용
RPC_URL=https://sepolia.infura.io/v3/YOUR_KEY
FACTORY_ADDRESS=0x...
PRIVATE_KEY=your_private_key  # 배포 시에만 필요
```

### Frontend (.env.local)

```bash
NEXT_PUBLIC_CHAIN_ENV=sepolia
NEXT_PUBLIC_API_URL=http://localhost:8080
NEXT_PUBLIC_SEPOLIA_RPC_URL=https://sepolia.infura.io/v3/YOUR_KEY
```

## 개발 현황

| 항목 | 상태 |
|------|------|
| 컨트랙트 설계 | 완료 |
| 컨트랙트 구현 | 완료 |
| Go 백엔드 API | 완료 |
| Next.js 프론트엔드 | 완료 |
| Docker 설정 | 완료 |
| 테스트넷 배포 | 예정 |
| 프로덕션 배포 | 예정 |

## 라이선스

MIT
