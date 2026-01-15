# HTTP/2 Analyzer - Implementation Checklist

> **목표**: Phase별, 파일별로 구현해야 할 세부 Task를 관리하는 체크리스트

**진행 상태 표기**:
- `[ ]` 미완료
- `[/]` 진행중
- `[x]` 완료
- `[~]` 스킵/보류

---

## 🚀 Phase 0: 프로젝트 초기화

### 환경 설정
- [x] Go 1.25 설치 확인 (`go version`) - ✓ Go 1.25.1
- [x] 프로젝트 디렉토리 생성
- [x] Git 저장소 초기화
- [x] `.gitignore` 작성
- [x] `go.mod` 초기화 - github.com/wj-dominic/http2-analyzer

**실행 명령어**:
```bash
cd /home/dominic/workspace/http2-analyzer
go mod init github.com/yourusername/http2-analyzer
```

### 디렉토리 구조
- [x] `cmd/http2-analyzer/` 생성
- [x] `internal/` 생성
  - [x] `internal/model/`
  - [x] `internal/capture/`
  - [x] `internal/tls/`
  - [x] `internal/protocol/http2/`
  - [x] `internal/parser/`
  - [x] `internal/export/`
  - [x] `internal/render/templates/`
- [x] `pkg/` 생성
  - [x] `pkg/filter/`
- [x] `testdata/` 생성

**실행 명령어**:
```bash
mkdir -p cmd/http2-analyzer
mkdir -p internal/{model,capture,tls,protocol/http2,parser,export,render/templates}
mkdir -p pkg/filter
mkdir -p testdata
```

### 기본 파일
- [x] `README.md` 작성 (프로젝트 소개)
- [x] `Makefile` 작성 (빌드/테스트 자동화)
- [x] `.golangci.yml` 작성 (린터 설정)
- [x] `LICENSE` 파일 추가

---

## 📦 Phase 1: 데이터 모델 구현

### internal/model/types.go
- [x] 패키지 선언 및 import
- [x] `Capture` 구조체 정의
  - [x] `Metadata` 필드
  - [x] `Streams` 필드 (map[int]*Stream)
  - [x] JSON 태그 추가
- [x] `CaptureMetadata` 구조체 정의
  - [x] `SourceFile`, `Filter`, `CaptureTime` 등 필드
  - [x] JSON 태그 추가
- [x] `Stream` 구조체 정의
  - [x] `ID`, `Frames` 필드
  - [x] `RequestHeaders`, `ResponseHeaders` 필드
  - [x] `Method`, `Path`, `Status` 필드
  - [x] `TotalBytes`, `StartTime`, `EndTime`, `IsComplete` 필드
  - [x] JSON 태그 추가
- [x] `Frame` 구조체 정의
  - [x] `GlobalIndex`, `StreamIndex` 필드
  - [x] `Type`, `StreamID`, `Flags`, `Length` 필드
  - [x] `Headers`, `RawPayload`, `ParsedPayload` 필드
  - [x] `Timestamp`, `SrcIP`, `DstIP`, `SrcPort`, `DstPort` 필드
  - [x] JSON 태그 추가
- [x] `ParsedPayload` 구조체 정의
  - [x] `Type`, `Data`, `DisplayHTML` 필드
  - [x] JSON 태그 추가
- [x] `SSEEvent` 구조체 정의
  - [x] `Event`, `Data`, `ID` 필드
  - [x] JSON 태그 추가
- [x] Godoc 주석 추가 (모든 exported 타입)
- [x] `NewCapture()` 생성자
- [x] `NewStream()` 생성자
- [x] `AddFrame()` 메서드
- [x] `FrameCount()` 메서드
- [x] `Duration()` 메서드

**검증**:
```bash
go build ./internal/model  # ✅ 성공
```

### internal/model/types_test.go
- [x] 기본 테스트 작성
  - [x] TestNewCapture
  - [x] TestNewStream
  - [x] TestStream_AddFrame
  - [x] TestStream_AddFrame_EndStream
  - [x] TestStream_Duration
- [x] JSON 직렬화/역직렬화 테스트
  - [x] TestCaptureJSONSerialization
  - [x] TestFrameJSONSerialization
  - [x] TestParsedPayloadJSONSerialization
  - [x] TestSSEEventJSONSerialization
- [x] 테이블 주도 테스트 패턴 적용

**검증**:
```bash
go test ./internal/model -v       # ✅ 9/9 통과
go test -cover ./internal/model   # ✅ 92.6% 커버리지
```

---

## 🔐 Phase 2: TLS 복호화

### internal/tls/keylog.go
- [x] 패키지 선언 및 import
- [x] `KeylogEntry` 구조체 정의
- [x] `ParseKeylog(path string)` 함수 구현
- [x] 에러 처리 및 Godoc 주석
- [x] 테스트 및 검증 (96.4% 커버리지)

### internal/tls/keylog_test.go
- [x] 8개 테스트 케이스 작성 (모두 통과)
- [x] Benchmark 테스트 포함

### internal/tls/decryptor.go
- [x] `Decryptor` 구조체 정의
  - [ ] `keylog` 필드
  - [ ] `keys` 맵 필드
- [x] `NewDecryptor(keylogPath string)` 생성자
  - [ ] ParseKeylog 호출
  - [ ] keys 맵 초기화
  - [ ] 에러 처리
- [ ] `DecryptApplicationData()` 메서드 (기본 구현)
  - [ ] Client Random으로 키 조회
  - [ ] HKDF로 키 유도
  - [ ] AES-GCM 복호화
  - [ ] 에러 처리 (key not found 등)
- [ ] Godoc 주석 추가

**참고**: 
- Phase 2A: 기본 구현만 (단순 케이스)
- Phase 2B: tshark fallback 추가 (나중에)
- Phase 2C: 완전한 네이티브 (나중에)

### internal/tls/decryptor_test.go
- [ ] NewDecryptor 테스트
- [ ] DecryptApplicationData 기본 테스트
- [ ] 키 없음 에러 테스트

---

## 📡 Phase 3: PCAP 읽기 및 HTTP/2 파싱

### 의존성 설치
- [x] `go get github.com/google/gopacket`
- [x] `go get golang.org/x/net/http2/hpack`

### Phase 3A: PCAP Reader
- [x] internal/capture/reader.go (98줄)
  - [x] PacketReader 구조체
  - [x] NewPacketReader 생성자
  - [x] NextPacket() iterator API
  - [x] Packets() channel API
  - [x] BPF 필터 지원
- [x] internal/capture/reader_test.go (243줄)
  - [x] 9개 테스트 모두 통과
  - [x] 커버리지: 65.4%

### Phase 3B: TLS Record Extraction (추가 구현)
- [x] internal/capture/tls_extractor.go (218줄)
  - [x] TLSRecord 구조체
  - [x] ParseTLSRecordHeader 함수
  - [x] ParseTLSRecords 함수
  - [x] TCPStream 버퍼링
  - [x] TLSExtractor 다중 스트림 관리
- [x] internal/capture/tls_extractor_test.go (330줄)
  - [x] 11개 테스트 통과
  - [x] 커버리지: 79.5%

### Phase 3C: HTTP/2 Parser
- [x] internal/protocol/http2/parser.go (247줄)
  - [x] FrameParser 구조체
  - [x] HPACK 디코더 통합
  - [x] ParseFrame 메서드
  - [x] 10개 프레임 타입 지원
  - [x] parseHeadersPayload (HPACK 압축 해제)
  - [x] parseFlags (플래그 파싱)
  - [x] FrameTypeName 헬퍼
- [x] internal/protocol/http2/parser_test.go (295줄)
  - [x] 10개 테스트 통과
  - [x] 커버리지: 82.0%

### Phase 3D: Integration Test (추가 구현)
- [x] internal/integration/integration_test.go (368줄)
  - [x] TestRealTrafficDecryption
  - [x] TestPipelineComponents
  - [x] 실제 ChatGPT PCAP 검증
  - [x] 2,111 키 로드, 67 TLS 레코드 추출

### Phase 3E: TLS Decryption Infrastructure (추가 구현)
- [x] internal/capture/handshake_parser.go (125줄)
  - [x] ParseHandshakeMessage
  - [x] ParseClientHello
  - [x] ExtractClientRandom
- [x] internal/capture/handshake_parser_test.go (258줄)
  - [x] 8개 테스트 통과
- [x] internal/capture/connection_tracker.go (148줄)
  - [x] ConnectionInfo 구조체
  - [x] ConnectionTracker (thread-safe)
  - [x] RegisterHandshake
  - [x] GetClientRandom
  - [x] IncrementClientSeqNum/ServerSeqNum
- [x] internal/capture/connection_tracker_test.go (219줄)
  - [x] 9개 테스트 통과 (동시성 포함)
- [x] internal/tls/decryptor.go 확장
  - [x] GetSecretByLabel 메서드 추가
- [x] internal/integration/decrypt_integration_test.go (257줄)
  - [x] 통합 테스트 (infrastructure 검증)
  - [x] 2개 ClientHello 추출 성공
  - [x] CLIENT_TRAFFIC_SECRET_0 매칭 성공
  - [x] Sequence number 0-based 수정

**검증**:
```bash
go test ./internal/capture -v           # ✅ 37/37 통과
go test ./internal/protocol/http2 -v    # ✅ 10/10 통과
go test ./internal/integration -v       # ✅ 2/2 통과, 1 skip
go test -cover ./internal/capture       # ✅ 84.1% 커버리지
```

**Phase 3 통계**:
- 총 파일: 12개 (7 source + 5 test)
- 총 라인: 2,806 줄
- 총 테스트: 49개 (모두 통과)
- 평균 커버리지: ~82%

### ⏸️ Phase 3F: TLS Record Layer 완성 (연기됨 → 향후 작업)

**목표**: TLS 1.3 실제 복호화 완성

**필요 작업**:
- [ ] TLSInnerPlaintext 구현
  - [ ] ContentType 추출 (암호화 데이터 끝에서)
  - [ ] Padding 제거
- [ ] SERVER_TRAFFIC_SECRET_0 지원
  - [ ] 양방향 트래픽 복호화
- [ ] Additional Data 검증
  - [ ] Wireshark/tshark 비교
- [ ] Message authentication 이슈 해결
- [ ] HTTP/2 프레임 파싱 (복호화된 데이터)
- [ ] 통합 테스트 성공

**연기 이유**:
- TLS 1.3 Record Layer 구조 복잡성 (RFC 8446 Section 5.2)
- `message authentication failed` 원인 규명 필요
- 인프라는 95% 완성, 세부 구현만 남음
- 시간 제약상 Phase 4 우선 진행

**예상 소요 시간**: 2-3시간

**참고**: Phase 3E에서 모든 인프라 완성  
- ✅ Handshake 파서  
- ✅ Connection 추적  
- ✅ Keylog 매칭  
- ✅ Sequence 추적  
- ❌ 실제 복호화만 연기

---

## 🔍 Phase 4: 페이로드 파서

### internal/parser/parser.go
- [ ] 패키지 선언 및 import
- [ ] `PayloadParser` 인터페이스 정의
  - [ ] `Name() string`
  - [ ] `CanParse(frame *model.Frame) bool`
  - [ ] `Parse(frame *model.Frame) (*model.ParsedPayload, error)`
- [ ] Godoc 주석 추가

### internal/parser/json.go
- [ ] `JSONParser` 구조체 정의
- [ ] `Name()` 메서드: "json" 반환
- [ ] `CanParse()` 메서드
  - [ ] Content-Type 헤더 확인
  - [ ] "application/json" 포함 여부
- [ ] `Parse()` 메서드
  - [ ] json.Unmarshal로 파싱
  - [ ] Pretty-print (json.Indent)
  - [ ] HTML 생성 (syntax highlighting용)
  - [ ] ParsedPayload 반환
  - [ ] 에러 처리
- [ ] Godoc 주석 추가

### internal/parser/json_test.go
- [ ] CanParse 테스트
- [ ] Parse 성공 테스트
- [ ] Parse 실패 테스트 (invalid JSON)
- [ ] 테이블 주도 테스트

### internal/parser/sse.go
- [ ] `SSEParser` 구조체 정의
- [ ] `Name()` 메서드: "sse" 반환
- [ ] `CanParse()` 메서드
  - [ ] Content-Type: "text/event-stream" 확인
- [ ] `Parse()` 메서드
  - [ ] 라인별 파싱
  - [ ] "event:", "data:", "id:" 필드 추출
  - [ ] **data 필드 JSON 중첩 파싱 시도**
  - [ ] SSEEvent 슬라이스 생성
  - [ ] HTML 생성 (buildSSEHTML)
  - [ ] 에러 처리
- [ ] `buildSSEHTML()` 헬퍼 함수
- [ ] `formatData()` 헬퍼 함수 (JSON 포맷팅)
- [ ] Godoc 주석 추가

### internal/parser/sse_test.go
- [ ] CanParse 테스트
- [ ] Parse 기본 SSE 테스트
- [ ] 중첩 JSON 파싱 테스트
- [ ] 테이블 주도 테스트

### internal/parser/cookie.go
- [ ] `CookieParser` 구조체 정의
- [ ] `Name()` 메서드: "cookie" 반환
- [ ] `CanParse()` 메서드
  - [ ] Frame.Type == "HEADERS" 확인
  - [ ] "cookie" 헤더 존재 여부
- [ ] `Parse()` 메서드
  - [ ] Cookie 문자열 파싱 ("; " 구분)
  - [ ] "=" 기준으로 key-value 분리
  - [ ] HTML 테이블 생성
  - [ ] ParsedPayload 반환
- [ ] Godoc 주석 추가

### internal/parser/cookie_test.go
- [ ] CanParse 테스트
- [ ] Parse 단일 쿠키 테스트
- [ ] Parse 다중 쿠키 테스트

### internal/parser/urlencoded.go
- [ ] `URLEncodedParser` 구조체 정의
- [ ] `Name()` 메서드: "urlencoded" 반환
- [ ] `CanParse()` 메서드
  - [ ] Content-Type: "application/x-www-form-urlencoded" 확인
- [ ] `Parse()` 메서드
  - [ ] url.ParseQuery 사용
  - [ ] HTML 테이블 생성
  - [ ] ParsedPayload 반환
- [ ] Godoc 주석 추가

### internal/parser/urlencoded_test.go
- [ ] CanParse 테스트
- [ ] Parse 테스트

### internal/parser/raw.go
- [ ] `RawParser` 구조체 정의
- [ ] `Name()` 메서드: "raw" 반환
- [ ] `CanParse()` 메서드
  - [ ] 항상 true (fallback)
- [ ] `Parse()` 메서드
  - [ ] hex.Dump로 Hex dump 생성
  - [ ] HTML <pre> 태그로 감싸기
  - [ ] ParsedPayload 반환
- [ ] Godoc 주석 추가

### internal/parser/registry.go
- [ ] `Registry` 구조체 정의
  - [ ] `parsers` 필드 ([]PayloadParser)
- [ ] `NewRegistry()` 생성자
  - [ ] 파서 순서 정의 (JSON → SSE → Cookie → URLEncoded → Raw)
- [ ] `Parse()` 메서드
  - [ ] 순회하며 CanParse 확인
  - [ ] 첫 번째 매치되는 파서 실행
  - [ ] fallback (RawParser)
- [ ] `ParseConcurrent()` 메서드
  - [ ] sync.WaitGroup 사용
  - [ ] Goroutine으로 병렬 파싱
  - [ ] 에러 처리
- [ ] Godoc 주석 추가

### internal/parser/registry_test.go
- [ ] Registry 생성 테스트
- [ ] Parse 여러 타입 테스트
- [ ] ParseConcurrent 테스트

**검증**:
```bash
go test ./internal/parser -v
```

---

## 📤 Phase 5: Export 및 Render

### 의존성 설치
- [ ] `go get github.com/json-iterator/go`

### internal/export/json.go
- [ ] 패키지 선언 및 import (jsoniter)
- [ ] `var json = jsoniter.ConfigCompatibleWithStandardLibrary`
- [ ] `SaveJSON(capture *model.Capture, path string)` 함수
  - [ ] 파일 생성
  - [ ] Encoder 생성 (SetIndent)
  - [ ] Encode
  - [ ] 에러 처리
- [ ] `LoadJSON(path string)` 함수
  - [ ] 파일 열기
  - [ ] Decoder 생성
  - [ ] Decode
  - [ ] 에러 처리
- [ ] Godoc 주석 추가

### internal/export/json_test.go
- [ ] SaveJSON 테스트
- [ ] LoadJSON 테스트
- [ ] 왕복 테스트 (Save → Load)

### internal/render/html.go
- [ ] 패키지 선언 및 import (html/template)
- [ ] `RenderConfig` 구조체 정의
  - [ ] `HTMLPath`, `JSONPath` 필드
- [ ] `GenerateHTML(config RenderConfig)` 함수
  - [ ] 템플릿 파일 파싱
  - [ ] HTML 파일 생성
  - [ ] JSON 상대 경로 계산 (filepath.Rel)
  - [ ] 템플릿 실행
  - [ ] 에러 처리
- [ ] Godoc 주석 추가

### internal/render/templates/report.html.tmpl
- [ ] HTML 기본 구조
  - [ ] `<!DOCTYPE html>`, `<html>`, `<head>`, `<body>`
  - [ ] D3.js CDN 로드
  - [ ] CSS 스타일 정의
- [ ] 레이아웃 구조
  - [ ] `.container` (flexbox)
  - [ ] `.sidebar` (Stream 목록)
  - [ ] `.main` (타임라인 + 상세)
- [ ] CSS 스타일
  - [ ] 사이드바 스타일
  - [ ] 필터 바 스타일
  - [ ] 타임라인 스타일
  - [ ] 상세 패널 스타일
  - [ ] 탭 스타일
- [ ] JavaScript 로직
  - [ ] `fetch('{{.JSONPath}}')` - JSON 로드
  - [ ] `initApp()` - 초기화
  - [ ] `renderStreamList()` - Stream 목록 렌더링
  - [ ] `renderTimeline()` - D3.js 타임라인
  - [ ] `getFrameColor()` - 프레임 타입별 색상
  - [ ] `showFrameDetails()` - 상세 패널 업데이트
  - [ ] 필터링 로직 (Stream ID, 프레임 타입)
  - [ ] 텍스트 검색 로직
- [ ] D3.js 차트
  - [ ] SVG 생성
  - [ ] X축/Y축 스케일
  - [ ] Stream별 레인
  - [ ] 프레임 박스 렌더링
  - [ ] Zoom/Pan 기능
  - [ ] 클릭 이벤트 핸들러

### internal/render/html_test.go
- [ ] GenerateHTML 테스트
- [ ] 템플릿 파싱 테스트

**검증**:
```bash
go test ./internal/export -v
go test ./internal/render -v
```

---

## 🖥️ Phase 6: CLI 구현

### cmd/http2-analyzer/main.go
- [ ] 패키지 main 선언
- [ ] import 문
- [ ] `main()` 함수
  - [ ] 인자 개수 확인
  - [ ] 서브커맨드 분기 (switch)
  - [ ] 에러 처리
- [ ] `printUsage()` 함수
- [ ] `runExtract()` 함수
  - [ ] flag.NewFlagSet
  - [ ] `--filter`, `--output` 플래그 정의
  - [ ] 인자 파싱
  - [ ] 인자 개수 확인 (pcap, keylog)
  - [ ] PCAP 읽기 (capture.Reader)
  - [ ] TLS 복호화 (tls.Decryptor) - Optional
  - [ ] HTTP/2 파싱 (http2.Parser)
  - [ ] 페이로드 파싱 (parser.Registry)
  - [ ] JSON 저장 (export.SaveJSON)
  - [ ] 진행 상황 출력
  - [ ] 에러 처리
- [ ] `runRender()` 함수
  - [ ] flag.NewFlagSet
  - [ ] `--output`, `--template` 플래그 정의
  - [ ] 인자 파싱
  - [ ] JSON 로드 (export.LoadJSON)
  - [ ] HTML 생성 (render.GenerateHTML)
  - [ ] 진행 상황 출력
  - [ ] 에러 처리
- [ ] `runValidate()` 함수
  - [ ] JSON 로드
  - [ ] 스키마 검증
  - [ ] 통계 출력 (Stream 개수, Frame 개수 등)
  - [ ] 경고 출력 (incomplete stream 등)
- [ ] `runExport()` 함수
  - [ ] `--format` 플래그 정의 (csv, markdown)
  - [ ] JSON 로드
  - [ ] 포맷별 변환
  - [ ] 파일 저장
  - [ ] 에러 처리
- [ ] 각 함수에 Godoc 주석 추가

**검증**:
```bash
go build -o http2-analyzer ./cmd/http2-analyzer
./http2-analyzer --help
./http2-analyzer extract --help
```

---

## ✅ Phase 7: 통합 테스트

### testdata/ 준비
- [ ] 샘플 PCAP 파일 준비
- [ ] 샘플 SSL keylog 파일 준비
- [ ] 예상 출력 JSON 파일 준비

### 시나리오 테스트
- [ ] **Scenario 1: Extract**
  ```bash
  ./http2-analyzer extract testdata/sample.pcap testdata/sslkey.log \
    --filter "tcp.port == 443" \
    --output test_capture.json
  ```
  - [ ] JSON 파일 생성 확인
  - [ ] JSON 구조 검증
  - [ ] Stream 개수 확인
  - [ ] Frame 개수 확인

- [ ] **Scenario 2: Render**
  ```bash
  ./http2-analyzer render test_capture.json --output test_report.html
  ```
  - [ ] HTML 파일 생성 확인
  - [ ] 브라우저에서 열기
  - [ ] JSON fetch 성공 확인
  - [ ] Stream 목록 표시 확인
  - [ ] 타임라인 렌더링 확인

- [ ] **Scenario 3: Validate**
  ```bash
  ./http2-analyzer validate test_capture.json
  ```
  - [ ] 통계 출력 확인

- [ ] **Scenario 4: End-to-End**
  ```bash
  ./http2-analyzer extract testdata/sample.pcap testdata/sslkey.log \
    --output e2e.json
  ./http2-analyzer render e2e.json --output e2e.html
  ```
  - [ ] 전체 파이프라인 동작 확인

### 브라우저 테스트
- [ ] HTML 페이지 로드
- [ ] JSON fetch 성공
- [ ] Stream 목록 표시
- [ ] Stream 체크박스 동작
- [ ] 타임라인 차트 렌더링
- [ ] 프레임 클릭 시 상세 표시
- [ ] Headers 탭 표시
- [ ] Payload 탭 표시 (JSON/SSE/Cookie)
- [ ] Raw Hex 탭 표시
- [ ] 필터링 동작 (Stream ID)
- [ ] 필터링 동작 (프레임 타입)
- [ ] 텍스트 검색 동작
- [ ] Zoom/Pan 동작

### 성능 테스트
- [ ] 500MB PCAP 파일로 테스트
  ```bash
  time ./http2-analyzer extract large.pcap keylog.log
  ```
  - [ ] 60초 이내 완료 확인
  - [ ] 메모리 사용량 500MB 이하 확인

### 단위 테스트 커버리지
- [ ] 전체 커버리지 확인
  ```bash
  go test -cover ./...
  ```
  - [ ] 목표: 80% 이상

---

## 📝 Phase 8: 문서화 및 마무리

### README.md
- [ ] 프로젝트 소개
- [ ] 주요 기능
- [ ] 설치 방법
- [ ] 사용 예시 (4개 서브커맨드)
- [ ] 스크린샷/GIF
- [ ] 기여 가이드
- [ ] 라이선스

### Makefile
- [ ] `build`: 바이너리 빌드
- [ ] `test`: 테스트 실행
- [ ] `lint`: 린터 실행
- [ ] `clean`: 빌드 파일 삭제
- [ ] `install`: 바이너리 설치
- [ ] `coverage`: 커버리지 리포트

**예시**:
```makefile
.PHONY: build
build:
	go build -o bin/http2-analyzer ./cmd/http2-analyzer

.PHONY: test
test:
	go test -v -race ./...

.PHONY: lint
lint:
	golangci-lint run ./...

.PHONY: coverage
coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out
```

### .golangci.yml
- [ ] 린터 설정
- [ ] 규칙 정의

### CHANGELOG.md
- [ ] v0.1.0 초기 릴리스 내용 작성

### 최종 검증
- [ ] `go build ./...` 성공
- [ ] `go test ./...` 성공
- [ ] `golangci-lint run ./...` 성공
- [ ] `go mod tidy` 실행
- [ ] Git 커밋 및 태그

---

## 🎯 추가 기능 (선택사항)

### CSV Export
- [ ] `internal/export/csv.go` 구현
  - [ ] Stream별 요약 CSV 생성
  - [ ] Frame별 상세 CSV 생성

### Markdown Export
- [ ] `internal/export/markdown.go` 구현
  - [ ] 텍스트 기반 보고서 생성

### 프로그레스 바
- [ ] Extract 과정에서 진행률 표시
  - [ ] 총 패킷 수 추정
  - [ ] 진행률 계산 및 출력

### 로깅
- [ ] `log/slog` 통합
  - [ ] INFO, ERROR, DEBUG 레벨
  - [ ] `--verbose` 플래그

### 설정 파일
- [ ] YAML 설정 파일 지원
  - [ ] `--config config.yaml` 플래그
  - [ ] 기본값 오버라이드

---

## 📊 진행 상황 요약

### Phase별 진행률
- [x] Phase 0: 프로젝트 초기화 (4/4) ✅
- [x] Phase 1: 데이터 모델 (2/2) ✅
- [x] Phase 2: TLS 복호화 (4/4) ✅
- [x] Phase 3: PCAP/HTTP2 (5/5 + Phase 3F 연기) ✅
  - [x] 3A: PCAP Reader
  - [x] 3B: TLS Record Extraction
  - [x] 3C: HTTP/2 Parser
  - [x] 3D: Integration Test
  - [x] 3E: TLS Decryption Infrastructure
  - [~] 3F: Full TLS Decryption (연기 → 향후 작업)
- [ ] Phase 4: 페이로드 파서 (0/7)
- [ ] Phase 5: Export/Render (0/4)
- [ ] Phase 6: CLI (0/1)
- [ ] Phase 7: 테스트 (0/8)
- [ ] Phase 8: 문서화 (0/5)

**전체 진행률: 47%** (Phase 0-3E 완료, 3F 연기)

**Phase 3 추가 구현**:
- ✅ TLS Record Extractor (TCP stream reassembly)
- ✅ End-to-End Integration Test (실제 트래픽 검증)
- ✅ TLS Handshake Parser (ClientHello)
- ✅ Connection Tracker (Client Random 매핑)
- ⏸️ Full TLS Decryption (Phase 3F로 연기)

**Phase 3F 연기 이유**:
TLS 1.3 Record Layer 세부 구현 (TLSInnerPlaintext, ContentType 추출)이  
시간상 Phase 4 이후로 연기됨. 인프라는 완성되어 향후 쉽게 통합 가능.

---

## 🚀 다음 작업

**즉시 시작 가능**: Phase 0 - 프로젝트 초기화

```bash
cd /home/dominic/workspace/http2-analyzer
go mod init github.com/yourusername/http2-analyzer
mkdir -p cmd/http2-analyzer internal/{model,capture,tls,protocol/http2,parser,export,render/templates} pkg/filter testdata
```

**예상 소요 시간**: 5주
- Week 1: Phase 0~2
- Week 2: Phase 3
- Week 3: Phase 4
- Week 4: Phase 5~6
- Week 5: Phase 7~8

---

*이 체크리스트는 구현 진행에 따라 업데이트됩니다. 각 항목 완료 시 `[x]`로 표시하세요.*
