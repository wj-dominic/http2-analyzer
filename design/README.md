# HTTP/2 Packet Analyzer - Technical Design Document

## 📚 문서 개요

이 문서는 HTTP/2 패킷 분석기의 기술적 설계를 총괄하는 인덱스입니다.

---

## 📂 설계 문서 구조

### 1. [Requirements](file:///home/dominic/workspace/http2-analyzer/design/requirements.md)
**목적**: 기능 및 비기능 요구사항 정의

**내용**:
- 20개 기능 요구사항 (FR-001 ~ FR-020)
- 9개 비기능 요구사항 (NFR-001 ~ NFR-009)
- UI/UX 요구사항
- CLI 명령어 사양
- 성공 기준

**주요 결정사항**:
- ✅ Go 1.21+ 사용
- ✅ 2단계 필터링 (CLI BPF + HTML JS)
- ✅ 프로토콜별 페이로드 파싱 (JSON, SSE, Cookie 등)
- ✅ Global + Stream-local Frame 인덱싱
- ✅ END_STREAM 플래그로 완료 판단

---

### 2. [Architecture](file:///home/dominic/workspace/http2-analyzer/design/architecture.md)
**목적**: 전체 시스템 아키텍처 및 기술 스택

**내용**:
- 프로젝트 구조 (디렉토리 레이아웃)
- 핵심 컴포넌트 설계
  - 데이터 모델 (Capture, Stream, Frame)
  - PCAP 읽기 (gopacket)
  - HTTP/2 파서 (HPACK 디코더)
  - 페이로드 파서 (JSON, SSE, Cookie 등)
  - CLI 구조
  - HTML 템플릿
- 성능 최적화 전략
- 필터링 구현
- 확장성 설계 (Protocol Abstraction)
- 의존성 (go.mod)

**주요 기술 선택**:
- ✅ `github.com/google/gopacket` - 패킷 파싱
- ✅ `golang.org/x/net/http2/hpack` - HPACK 디코딩
- ✅ `github.com/json-iterator/go` - 고성능 JSON
- ✅ D3.js v7 - 타임라인 시각화

---

### 3. [Implementation Plan](file:///home/dominic/.gemini/antigravity/brain/ea55fc7e-fd65-4f24-b739-1163b99b63e0/implementation_plan.md)
**목적**: 단계별 구현 계획 및 검증 방법

**내용**:
- 7개 Phase로 나눈 개발 계획
  1. 프로젝트 구조 + 데이터 모델
  2. TLS 복호화 (Go 네이티브)
  3. PCAP 읽기 + HTTP/2 파싱
  4. 페이로드 파서
  5. JSON Export + HTML Render
  6. CLI 구현
  7. 통합 테스트
- 각 Phase별 구현 파일 목록
- 검증 계획
- 위험 요소 및 완화 방안
- 개발 일정 권장안

**주요 구현 결정**:
- ✅ Go 네이티브 TLS 복호화 (3단계 접근)
- ✅ HTML과 JSON 분리 (fetch 로딩)
- ✅ Parser Registry 패턴
- ✅ Goroutine 병렬 처리

---

## 🎯 설계의 핵심 원칙

### 1. 성능 우선
- Go의 동시성 활용 (Goroutine)
- 스트리밍 방식 PCAP 처리
- 고성능 JSON 라이브러리 (jsoniter)

### 2. 확장성
- Protocol Analyzer 인터페이스 (HTTP/3, gRPC 추가 가능)
- Parser Registry (새 페이로드 파서 플러그인)

### 3. 사용성
- 2단계 필터링 (대용량 → 정밀 분석)
- 직관적인 CLI (extract, render, validate, export)
- Stream 중심 UI (개발자/네트워크 엔지니어 친화적)

### 4. 유지보수성
- 명확한 모듈 분리 (`internal/` 패키지)
- 강타입 시스템 (컴파일 타임 오류 검출)
- 80% 테스트 커버리지 목표

---

## 🔄 데이터 흐름

```
┌─────────┐     ┌──────────┐     ┌──────────┐     ┌──────────┐
│  PCAP   │ --> │   TLS    │ --> │  HTTP/2  │ --> │ Payload  │
│  File   │     │ Decrypt  │     │  Parser  │     │  Parser  │
└─────────┘     └──────────┘     └──────────┘     └──────────┘
                                                         │
                                                         v
┌─────────┐     ┌──────────┐     ┌──────────┐     ┌──────────┐
│  HTML   │ <-- │  Render  │ <-- │   JSON   │ <-- │ Capture  │
│ Report  │     │  Engine  │     │  Export  │     │  Object  │
└─────────┘     └──────────┘     └──────────┘     └──────────┘
     │
     v (fetch)
┌──────────┐
│   JSON   │
│   File   │
└──────────┘
```

---

## 📋 구현 체크리스트

### Phase 1: 기초 (Week 1)
- [ ] 프로젝트 구조 생성
- [ ] `go.mod` 초기화
- [ ] 데이터 모델 (`internal/model/types.go`)
- [ ] 빌드 성공 확인

### Phase 2: TLS (Week 1-2)
- [ ] Keylog 파서 (`internal/tls/keylog.go`)
- [ ] TLS 복호화 기본 구현 (`internal/tls/decryptor.go`)
- [ ] 단위 테스트

### Phase 3: HTTP/2 (Week 2)
- [ ] PCAP 리더 (`internal/capture/reader.go`)
- [ ] HTTP/2 파서 (`internal/protocol/http2/parser.go`)
- [ ] HPACK 디코더 통합

### Phase 4: 페이로드 (Week 3)
- [ ] 파서 인터페이스
- [ ] JSON 파서
- [ ] SSE 파서 (중첩 JSON 지원)
- [ ] Cookie 파서
- [ ] URLEncoded 파서
- [ ] Raw 파서
- [ ] Registry 구현

### Phase 5: Export (Week 4)
- [ ] JSON 직렬화 (`internal/export/json.go`)
- [ ] HTML 렌더러 (`internal/render/html.go`)
- [ ] HTML 템플릿 (`report.html.tmpl`)
- [ ] JavaScript fetch 로직

### Phase 6: CLI (Week 4)
- [ ] `main.go` 구현
- [ ] `extract` 서브커맨드
- [ ] `render` 서브커맨드
- [ ] `validate` 서브커맨드
- [ ] `export` 서브커맨드

### Phase 7: 테스트 (Week 5)
- [ ] 단위 테스트 (80% 커버리지)
- [ ] 통합 테스트
- [ ] 성능 테스트 (500MB PCAP)
- [ ] 브라우저 테스트
- [ ] README 작성

---

## 🛠️ 개발 환경 설정

### 필수 도구
```bash
# Go 설치 (1.25)
go version  # go version go1.25 linux/amd64

# 의존성 설치
go mod init github.com/yourusername/http2-analyzer
go get github.com/google/gopacket
go get golang.org/x/net/http2
go get github.com/json-iterator/go

# 코드 스타일 체크
golangci-lint run ./...

# 빌드
go build -o http2-analyzer ./cmd/http2-analyzer

# 테스트
go test ./...

# 커버리지
go test -cover ./...
```

**코딩 스타일**: [golang_style.md](file:///home/dominic/workspace/http2-analyzer/design/golang_style.md) 참고
- Accept interfaces, return structs
- 명시적 에러 처리 (error wrapping with %w)
- 작은 인터페이스 (1~3 메서드)
- Idiomatic Go 패턴 준수

---

## 📖 참고 자료

### HTTP/2 스펙
- [RFC 7540: HTTP/2](https://datatracker.ietf.org/doc/html/rfc7540)
- [RFC 7541: HPACK](https://datatracker.ietf.org/doc/html/rfc7541)

### Go 라이브러리
- [gopacket Documentation](https://pkg.go.dev/github.com/google/gopacket)
- [http2/hpack](https://pkg.go.dev/golang.org/x/net/http2/hpack)

### TLS 1.3
- [RFC 8446: TLS 1.3](https://datatracker.ietf.org/doc/html/rfc8446)
- [SSL Keylog Format](https://developer.mozilla.org/en-US/docs/Mozilla/Projects/NSS/Key_Log_Format)

---

## 🎓 학습 순서 (신규 개발자용)

1. **Go 기초 학습** (1주)
   - Go Tour
   - Effective Go
   
2. **패킷 분석 기초** (1주)
   - Wireshark 사용법
   - HTTP/2 프로토콜 이해
   
3. **gopacket 실습** (1주)
   - 샘플 PCAP 파싱
   - 레이어 탐색
   
4. **프로젝트 구현** (5주)
   - Implementation Plan 순서대로

---

*이 문서는 프로젝트의 기술적 청사진입니다. 구현 과정에서 발견된 이슈나 개선사항은 이 문서를 업데이트하여 반영합니다.*
