# Crowdfunding Platform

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
| Backend | Go |
| Blockchain | Ethereum (Sepolia → Mainnet) |
| Frontend | TBD |

## 프로젝트 구조

```
crowdfunding/
├── contracts/         # Solidity 스마트 컨트랙트
│   ├── Campaign.sol   # 개별 캠페인
│   └── Factory.sol    # 캠페인 생성 팩토리
│
├── backend/           # Go 백엔드
│   ├── cmd/           # 실행 파일
│   └── internal/      # 내부 패키지
│
├── frontend/          # 웹 프론트엔드 (예정)
│
├── scripts/           # 배포/컴파일 스크립트
│
├── deployments/       # 배포 정보 (네트워크별)
│
└── docs/              # 문서
```

## 핵심 기능

### Phase 1: MVP
- [ ] 캠페인 생성 (목표 금액, 마감일)
- [ ] 후원하기 (ETH 전송)
- [ ] 목표 달성 시 출금
- [ ] 목표 미달 시 환불

### Phase 2: 고급 기능
- [ ] 마일스톤 기반 출금
- [ ] 후원자 투표
- [ ] NFT 리워드

### Phase 3: 플랫폼
- [ ] 웹 UI
- [ ] 다중 캠페인 관리
- [ ] 검색/필터

## 실행 방법

```bash
# 컨트랙트 컴파일
./scripts/compile.sh

# 배포 (Sepolia)
go run backend/cmd/deploy/main.go

# 테스트
go test ./...
```

## 개발 현황

| 항목 | 상태 |
|------|------|
| 컨트랙트 설계 | 진행 중 |
| 컨트랙트 구현 | 예정 |
| 테스트넷 배포 | 예정 |
| 백엔드 API | 예정 |
| 프론트엔드 | 예정 |

## 라이선스

MIT
