# HTTP/2 Packet Analyzer

고성능 HTTP/2 트래픽 분석 도구 - TLS 암호화된 PCAP 파일을 복호화하고 Stream 단위로 시각화

## ✨ 주요 기능

- 🔐 **TLS 1.3 복호화**: SSL keylog 파일을 사용한 Go 네이티브 복호화
- 📊 **Stream 기반 분석**: HTTP/2 Stream ID별로 패킷 그룹화 및 시각화
- 🎯 **2단계 필터링**: CLI에서 IP/Port 필터 + HTML에서 Stream/Type 필터
- 🔍 **프로토콜별 파싱**: JSON, SSE (중첩 JSON 지원), Cookie, URL-encoded 자동 파싱
- 📈 **인터랙티브 UI**: D3.js 기반 타임라인 + 상세 패널
- ⚡ **고성능**: Go 1.25 기반, 동시성 처리로 대용량 PCAP 빠른 분석

## 🚀 설치

### 필수 요구사항
- Go 1.25+
- (옵션) tshark (복잡한 TLS 케이스용)

### 빌드
```bash
git clone https://github.com/wj-dominic/http2-analyzer.git
cd http2-analyzer
go build -o bin/http2-analyzer ./cmd/http2-analyzer
```

또는 Makefile 사용:
```bash
make build
```

## 📖 사용법

### 1. Extract - PCAP 파싱 및 JSON 생성
```bash
./bin/http2-analyzer extract <pcap> <keylog> [options]

# 예시
./bin/http2-analyzer extract capture.pcap sslkey.log \
  --filter "tcp.port == 443" \
  --output data.json
```

**옵션**:
- `--filter`: BPF 필터 (IP/Port 레벨)
- `--output`: JSON 파일 경로 (기본값: `capture.json`)

### 2. Render - HTML 보고서 생성
```bash
./bin/http2-analyzer render <json> [options]

# 예시
./bin/http2-analyzer render data.json --output report.html
```

**옵션**:
- `--output`: HTML 파일 경로 (기본값: `report.html`)
- `--template`: 커스텀 템플릿 경로 (옵션)

### 3. Validate - JSON 검증
```bash
./bin/http2-analyzer validate data.json

# 출력 예시:
# ✓ Valid JSON structure
# ✓ Total streams: 5
# ✓ Total frames: 47
# ⚠ Warnings: 1 incomplete stream
```

### 4. Export - 다른 포맷으로 변환
```bash
./bin/http2-analyzer export <json> [options]

# CSV 예시
./bin/http2-analyzer export data.json --format csv --output summary.csv

# Markdown 예시
./bin/http2-analyzer export data.json --format markdown --output report.md
```

## 🎨 HTML 보고서 기능

생성된 HTML 보고서는 다음 기능을 제공합니다:

- **Stream 목록** (좌측): 체크박스로 show/hide, HTTP 메서드/경로/상태 표시
- **타임라인 차트**: D3.js 기반, Zoom/Pan 지원
- **상세 패널** (하단): Headers, Payload, Raw Hex 탭
- **필터링**: Stream ID, 프레임 타입, 텍스트 검색
- **Payload 파싱**:
  - JSON: Syntax highlighting + 접기/펴기
  - SSE: 이벤트 목록 (중첩 JSON 자동 파싱)
  - Cookie: Name-Value 테이블
  - URL-encoded: 파라미터 테이블

## 🏗️ 아키텍처

```
cmd/
  http2-analyzer/     # CLI 진입점
internal/
  model/              # 데이터 구조 (Capture, Stream, Frame)
  capture/            # PCAP 읽기 (gopacket)
  tls/                # TLS 복호화 (Go native)
  protocol/http2/     # HTTP/2 파싱 (HPACK)
  parser/             # 페이로드 파서 (JSON, SSE, Cookie 등)
  export/             # JSON 직렬화
  render/             # HTML 생성
pkg/
  filter/             # 필터 엔진 (재사용 가능)
```

## 🧪 테스트

```bash
# 전체 테스트
make test

# 커버리지
make coverage

# 린터
make lint
```

## 📚 개발 가이드

- **코딩 스타일**: [design/golang_style.md](design/golang_style.md) 참고
- **아키텍처**: [design/architecture.md](design/architecture.md) 참고
- **요구사항**: [design/requirements.md](design/requirements.md) 참고
- **구현 계획**: [CHECKLIST.md](CHECKLIST.md) 참고

## 🤝 기여

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

**코딩 규칙**:
- Idiomatic Go 스타일 준수
- 테스트 커버리지 80% 이상 유지
- golangci-lint 통과 필수

## 📄 라이선스

MIT License - 자세한 내용은 [LICENSE](LICENSE) 참고

## 🙏 감사의 글

- [gopacket](https://github.com/google/gopacket) - 패킷 파싱
- [D3.js](https://d3js.org/) - 데이터 시각화
- [Go HTTP/2](https://golang.org/x/net/http2) - HPACK 디코딩

## 📞 문의

문제 발견 시 [이슈](https://github.com/wj-dominic/http2-analyzer/issues)를 등록해주세요.

---

**개발 상태**: 🚧 개발 중 (Phase 0 완료)
