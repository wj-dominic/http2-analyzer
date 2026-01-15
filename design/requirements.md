# HTTP/2 Analyzer - Requirements Specification (Go Implementation)

## 1. 개요
TLS 암호화된 HTTP/2 PCAP 파일과 SSL keylog 파일을 입력으로 받아, Go 언어로 구현된 고성능 분석 도구를 통해 트래픽을 복호화·파싱하고, Stream별로 구조화된 JSON 데이터와 인터랙티브 HTML 보고서를 생성한다.

## 2. 기능 요구사항 (Functional Requirements)

| 번호 | 요구사항 | 설명 |
|---|---|---|
| **FR-001** | **입력 파일 검증** | PCAP 파일과 SSL keylog 파일이 존재하고 읽을 수 있는지 확인한다. 존재하지 않을 경우 명확한 오류 메시지를 출력한다. |
| **FR-002** | **TLS 복호화** | tshark를 활용하거나 Go 네이티브 구현으로 TLS 1.3 트래픽을 복호화한다. SSL keylog 파일을 사용한다. |
| **FR-003** | **HTTP/2 프레임 파싱** | `gopacket` 라이브러리로 복호화된 패킷에서 HTTP/2 레이어를 추출하고, HPACK을 이용해 헤더를 디코딩한다. |
| **FR-004** | **Stream 단위 그룹화** | HTTP/2 Stream ID별로 프레임을 그룹화하여 관리한다. 각 Stream은 요청/응답 헤더, 페이로드, 통계 정보를 포함한다. |
| **FR-005** | **다중 프레임 지원** | 하나의 패킷에 여러 HTTP/2 프레임이 포함될 경우, 모든 프레임을 순회하며 각각을 Frame 구조체로 저장한다. |
| **FR-006** | **Frame 인덱싱** | 각 Frame은 Global Index(전체 패킷 중 순서)와 Stream Index(Stream 내 순서) 두 가지 인덱스를 가진다. |
| **FR-007** | **2단계 필터링** | **1단계**: CLI에서 BPF 필터(IP/Port)를 적용하여 PCAP 읽기 시점에 패킷을 제한한다. **2단계**: HTML에서 JavaScript로 Stream ID, 프레임 타입, 텍스트 검색 필터를 제공한다. |
| **FR-008** | **구조화된 모델** | Go struct로 `Capture` → `Stream` → `Frame` → `ParsedPayload` 계층 구조를 정의한다. JSON 태그를 포함하여 직렬화를 지원한다. |
| **FR-009** | **JSON 직렬화** | Capture 객체를 `capture.json` 파일에 저장한다. 파일은 UTF-8 인코딩이며, 읽기 쉬운 포맷(인덴트)으로 만든다. |
| **FR-010** | **Stream 메타데이터** | 각 Stream은 HTTP 메서드, 경로, 상태 코드, 총 바이트 수, 시작/종료 시간, 완료 여부(END_STREAM)를 포함한다. |
| **FR-011** | **프로토콜별 페이로드 파싱** | 페이로드를 Content-Type에 따라 자동 파싱한다: JSON, SSE (Server-Sent Events), Cookie, URL-encoded, Raw (fallback). |
| **FR-012** | **JSON 페이로드 파싱** | `application/json` Content-Type인 경우 JSON을 파싱하고 구조화된 데이터와 Pretty-print HTML을 생성한다. |
| **FR-013** | **SSE 중첩 JSON 파싱** | SSE의 `data:` 필드가 JSON 형식이면 자동으로 파싱하여 구조화된 데이터로 저장한다. |
| **FR-014** | **Cookie 파싱** | HEADERS 프레임의 `cookie` 헤더를 파싱하여 Name-Value 테이블 형태로 표시한다. (민감정보 마스킹 없음) |
| **FR-015** | **HTML 시각화** | `capture.json`을 읽어 D3.js 기반 인터랙티브 HTML을 생성한다. Stream은 좌측 목록 + 타임라인, 프레임 클릭 시 하단에 상세 정보 표시. |
| **FR-016** | **CLI 서브 커맨드** | `extract`, `render`, `validate`, `export` 서브 커맨드를 제공한다. |
| **FR-017** | **데이터 검증** | `validate` 명령으로 JSON 파일의 유효성, 스키마 버전, 통계 정보를 출력한다. |
| **FR-018** | **데이터 내보내기** | `export` 명령으로 JSON을 CSV, Markdown 등 다른 포맷으로 변환한다. |
| **FR-019** | **에러 핸들링** | 파싱 중 예외를 처리하고, 전체 분석이 중단되지 않도록 한다. 최종 단계에서 요약 오류 메시지를 출력한다. |
| **FR-020** | **프로토콜 확장성** | Protocol Analyzer 인터페이스를 정의하여 HTTP/3, gRPC 등 다른 프로토콜을 플러그인 방식으로 추가할 수 있도록 한다. |

## 3. 비기능 요구사항 (Non-Functional Requirements)

| 번호 | 요구사항 | 설명 |
|---|---|---|
| **NFR-001** | **성능** | 1GB PCAP 파일을 30초 이내에 파싱하고 JSON을 생성한다. Go의 동시성(Goroutine)을 활용하여 페이로드 파싱을 병렬 처리한다. |
| **NFR-002** | **메모리 효율** | 대용량 PCAP 처리 시 스트리밍 방식을 사용하여 메모리 사용량을 제한한다. (최대 500MB) |
| **NFR-003** | **확장성** | Parser Registry 패턴으로 새로운 페이로드 파서를 추가할 수 있다. Protocol Analyzer 인터페이스로 다른 프로토콜을 지원할 수 있다. |
| **NFR-004** | **이식성** | 단일 바이너리로 배포 가능하며, Linux/macOS/Windows에서 크로스 컴파일을 지원한다. |
| **NFR-005** | **사용성** | CLI 도움말(`-h/--help`)과 각 서브 커맨드별 사용 예시를 제공한다. |
| **NFR-006** | **보안** | 입력 파일을 그대로 읽기만 하며, 파일 쓰기 경로는 사용자 지정 경로로 제한한다. Cookie 값 마스킹은 하지 않는다. |
| **NFR-007** | **유지보수** | 코드는 `internal/` 패키지로 모듈화하고, 각 모듈에 단위 테스트를 작성한다. (목표: 80% 커버리지) |
| **NFR-008** | **시각적 품질** | HTML 보고서는 최신 브라우저(Chrome/Edge/Firefox)에서 정상 동작하고, 다크 모드를 지원한다. |
| **NFR-009** | **타입 안정성** | Go의 강타입 시스템을 활용하여 컴파일 타임에 타입 오류를 검출한다. |

## 4. UI/UX 요구사항

### HTML 보고서 레이아웃
```
┌─────────────────────────────────────────────────────────┐
│  [필터 바] [통계] [Export]                                │
├──────────┬──────────────────────────────────────────────┤
│          │  📊 Timeline View                            │
│  Streams │  ════════════════════════════════            │
│  (좌측)   │  1 ┤ H │ D │ D │ D │                        │
│          │  3 ┤ H │     D     │                         │
│  ☑ 1     │  5 ┤ H │ D │                                 │
│   GET /  │                                               │
│   200    ├──────────────────────────────────────────────┤
│          │  📋 Frame Details (Global #12, Stream #2)    │
│  ☑ 3     │                                               │
│   POST   │  [Headers] [Payload] [Raw Hex]               │
│   200    │                                               │
│          │  Payload (JSON):                             │
│  ☐ 5     │  {                                            │
│   GET    │    "userId": 12345,                           │
│   --     │    "items": [...]                             │
│          │  }                                            │
└──────────┴──────────────────────────────────────────────┘
```

### 상세 요구사항
- **좌측 Stream 목록**
  - 체크박스로 show/hide
  - Stream ID, HTTP 메서드, 경로, 상태 코드 표시
  - 정렬 옵션: ID/시간/크기 순
  
- **타임라인 차트**
  - X축: 상대 시간 (초)
  - Y축: Stream ID
  - 프레임: 색상별 구분 (HEADERS=파랑, DATA=초록, SETTINGS=노랑, RST_STREAM=빨강)
  - Zoom/Pan 지원 (D3.js)
  
- **상세 패널 (하단)**
  - 탭 구조: [Headers] [Payload] [Raw Hex]
  - Global Index와 Stream Index 모두 표시
  - Payload 탭은 파서별 맞춤 렌더링
    - JSON: Syntax highlighting
    - SSE: 이벤트 목록 (중첩 JSON 포함)
    - Cookie: 테이블
    - Raw: Hex dump

- **필터 기능 (JavaScript)**
  - Stream ID 검색
  - 프레임 타입 체크박스
  - 텍스트 검색 (헤더/페이로드 내용)

## 5. 제약 조건

- **언어**: Go 1.25 (idiomatic Go 스타일 준수, [golang_style.md](file:///home/dominic/workspace/http2-analyzer/design/golang_style.md) 참고)
- **외부 라이브러리**: 
  - `github.com/google/gopacket` (패킷 파싱)
  - `golang.org/x/net/http2` (HPACK 디코더)
  - `github.com/json-iterator/go` (고성능 JSON)
  - D3.js v7 (CDN, HTML 내 사용)
- **TLS 복호화**: tshark 의존 (추후 Go 네이티브로 마이그레이션 가능)
- **파일 경로**: 모든 생성 파일은 `--output` 옵션으로 지정된 경로에만 저장

## 6. 성공 기준 (Acceptance Criteria)

1. `extract` 명령이 PCAP + keylog를 읽고 BPF 필터를 적용하여 `capture.json`을 정확히 생성한다.
2. `capture.json`에 모든 Stream의 Frame이 Global Index와 Stream Index를 포함하여 저장된다.
3. `render` 명령이 `report.html`을 생성하고, 브라우저에서 Stream 목록, 타임라인, 상세 패널이 올바르게 표시된다.
4. HTML에서 JavaScript 필터가 정상 작동하여 Stream을 선택/해제하고 텍스트 검색이 가능하다.
5. JSON 페이로드가 Pretty-print 되어 표시되고, SSE data 필드의 JSON이 중첩 파싱된다.
6. 500MB PCAP 파일을 1분 이내에 전체 파이프라인을 완료한다.
7. 단위 테스트 커버리지가 80% 이상이다.

## 7. CLI 명령어 사양

### extract
```bash
http2-analyzer extract <pcap> <keylog> [--filter FILTER] [--output FILE]
```
- PCAP 파일과 keylog 파일을 읽고 TLS 복호화
- BPF 필터 적용 (옵션)
- HTTP/2 파싱 및 페이로드 파싱
- JSON 파일 출력 (기본값: `capture.json`)

### render
```bash
http2-analyzer render <json> [--output FILE] [--template FILE]
```
- JSON 파일을 읽고 HTML 보고서 생성
- 기본 템플릿 또는 커스텀 템플릿 사용 가능
- 출력 파일 (기본값: `report.html`)

### validate
```bash
http2-analyzer validate <json>
```
- JSON 파일의 유효성 검사
- 스키마 버전, Stream 개수, 프레임 개수, 경고 출력

### export
```bash
http2-analyzer export <json> [--format csv|markdown] [--output FILE]
```
- JSON을 다른 포맷으로 변환
- CSV: Stream별 요약 테이블
- Markdown: 텍스트 기반 보고서

---

*이 문서는 Go 언어 기반 구현을 위한 상세 요구사항 정의서이며, 향후 설계·구현 단계에서 참고한다.*
