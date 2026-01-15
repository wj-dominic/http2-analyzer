# HTTP/2 Packet Analyzer - Go 기반 아키텍처 설계

## 📋 설계 결정 사항

### 언어 선택: Go 1.25
**이유**:
- 네트워크/패킷 처리에 최적화 (gopacket 라이브러리)
- 메모리 효율적, 빠른 실행 속도
- 단일 바이너리 배포 가능 (크로스 컴파일)
- 강력한 타입 시스템과 동시성 지원
- 표준 라이브러리 풍부 (crypto/tls, html/template 등)
- **Idiomatic Go 스타일 엄수**: Accept interfaces/return structs, 명시적 에러 처리, 작은 인터페이스

**Python 대비 장점**:
| 항목 | Python (PyShark) | Go (gopacket) |
|------|-----------------|---------------|
| 성능 | 느림 (인터프리터) | 빠름 (컴파일) |
| 메모리 | 높음 | 낮음 (효율적) |
| TLS 복호화 | tshark 의존 | 직접 구현 가능 |
| 배포 | Python + 의존성 | 단일 바이너리 |
| 대용량 처리 | 제한적 | 스트리밍 지원 |
| 타입 안정성 | 약함 | 강함 |

---

## 🏗️ Go 아키텍처 개요

### 프로젝트 구조
```
http2-analyzer/
├── cmd/
│   └── http2-analyzer/
│       └── main.go              # CLI 진입점
├── internal/
│   ├── capture/
│   │   ├── reader.go            # PCAP 읽기
│   │   ├── decrypt.go           # TLS 복호화
│   │   └── filter.go            # 패킷 필터링
│   ├── protocol/
│   │   ├── analyzer.go          # 프로토콜 추상화 인터페이스
│   │   ├── http2/
│   │   │   ├── parser.go        # HTTP/2 프레임 파싱
│   │   │   ├── stream.go        # Stream 관리
│   │   │   └── types.go         # 데이터 타입
│   │   └── http3/               # 향후 확장
│   │       └── parser.go
│   ├── parser/
│   │   ├── registry.go          # 페이로드 파서 레지스트리
│   │   ├── json.go              # JSON 파서
│   │   ├── sse.go               # SSE 파서 (JSON 중첩 지원)
│   │   ├── cookie.go            # Cookie 파서
│   │   ├── urlencoded.go        # URL-encoded 파서
│   │   └── raw.go               # Fallback
│   ├── model/
│   │   └── types.go             # 공통 데이터 구조
│   ├── export/
│   │   ├── json.go              # JSON 직렬화
│   │   └── csv.go               # CSV 내보내기
│   └── render/
│       ├── html.go              # HTML 생성
│       └── templates/
│           └── report.html.tmpl # Go 템플릿
├── pkg/                         # 외부 공개 라이브러리 (재사용 가능)
│   └── filter/
│       └── display_filter.go    # Wireshark 스타일 필터
├── go.mod
├── go.sum
└── README.md
```

---

## 🔧 핵심 컴포넌트 설계

### 1. 데이터 모델 (`internal/model/types.go`)

```go
package model

import "time"

// Capture는 전체 캡처 세션을 나타냄
type Capture struct {
    Metadata  CaptureMetadata   `json:"metadata"`
    Streams   map[int]*Stream   `json:"streams"`  // Stream ID -> Stream
}

type CaptureMetadata struct {
    SourceFile    string    `json:"source_file"`
    Filter        string    `json:"filter,omitempty"`
    CaptureTime   time.Time `json:"capture_time"`
    AnalyzedTime  time.Time `json:"analyzed_time"`
    TotalPackets  int       `json:"total_packets"`
    TotalStreams  int       `json:"total_streams"`
}

// Stream은 HTTP/2 스트림 하나를 나타냄
type Stream struct {
    ID              int             `json:"id"`
    Frames          []*Frame        `json:"frames"`
    
    // 메타데이터
    RequestHeaders  map[string]string `json:"request_headers"`
    ResponseHeaders map[string]string `json:"response_headers"`
    Method          string            `json:"method"`      // :method
    Path            string            `json:"path"`        // :path
    Status          string            `json:"status"`      // :status
    
    // 통계
    TotalBytes      int64             `json:"total_bytes"`
    StartTime       time.Time         `json:"start_time"`
    EndTime         time.Time         `json:"end_time"`
    IsComplete      bool              `json:"is_complete"` // END_STREAM flag
}

// Frame은 HTTP/2 프레임 하나를 나타냄
type Frame struct {
    // 식별자
    GlobalIndex     int               `json:"global_index"`      // 전체 패킷 중 순서
    StreamIndex     int               `json:"stream_index"`      // Stream 내 순서
    
    // HTTP/2 정보
    Type            string            `json:"type"`              // HEADERS, DATA, etc.
    StreamID        int               `json:"stream_id"`
    Flags           map[string]bool   `json:"flags"`             // END_STREAM, PADDED, etc.
    Length          int               `json:"length"`
    
    // 페이로드
    Headers         map[string]string `json:"headers,omitempty"`
    RawPayload      []byte            `json:"raw_payload,omitempty"`
    ParsedPayload   *ParsedPayload    `json:"parsed_payload,omitempty"`
    
    // 네트워크 정보
    Timestamp       time.Time         `json:"timestamp"`
    SrcIP           string            `json:"src_ip"`
    DstIP           string            `json:"dst_ip"`
    SrcPort         int               `json:"src_port"`
    DstPort         int               `json:"dst_port"`
}

// ParsedPayload는 파싱된 페이로드를 나타냄
type ParsedPayload struct {
    Type        string      `json:"type"`         // "json", "sse", "cookie", "raw"
    Data        interface{} `json:"data"`         // 구조화된 데이터
    DisplayHTML string      `json:"display_html"` // HTML 렌더링용
}

// SSEEvent는 Server-Sent Event 하나를 나타냄
type SSEEvent struct {
    Event string      `json:"event,omitempty"` // event: 필드
    Data  interface{} `json:"data"`            // data: 필드 (JSON이면 파싱됨)
    ID    string      `json:"id,omitempty"`    // id: 필드
}
```

### 2. PCAP 읽기 및 TLS 복호화 (`internal/capture/`)

#### gopacket 사용
Go에서는 `google/gopacket` 라이브러리 사용:

```go
package capture

import (
    "github.com/google/gopacket"
    "github.com/google/gopacket/pcapgo"
    "github.com/google/gopacket/layers"
)

type Reader struct {
    pcapPath    string
    keylogPath  string
    filter      string
}

func NewReader(pcapPath, keylogPath, filter string) *Reader {
    return &Reader{
        pcapPath:   pcapPath,
        keylogPath: keylogPath,
        filter:     filter,
    }
}

func (r *Reader) Read() ([]gopacket.Packet, error) {
    // 1. PCAP 파일 열기
    handle, err := pcap.OpenOffline(r.pcapPath)
    if err != nil {
        return nil, err
    }
    defer handle.Close()
    
    // 2. BPF 필터 적용 (IP/Port 레벨)
    if r.filter != "" {
        if err := handle.SetBPFFilter(r.filter); err != nil {
            return nil, err
        }
    }
    
    // 3. 패킷 읽기
    packetSource := gopacket.NewPacketSource(handle, handle.LinkType())
    var packets []gopacket.Packet
    
    for packet := range packetSource.Packets() {
        packets = append(packets, packet)
    }
    
    return packets, nil
}
```

#### TLS 복호화 전략

**Option A: tshark 외부 호출** (단순, 빠른 구현)
```go
func (r *Reader) DecryptWithTshark() error {
    // tshark로 복호화된 PCAP 생성
    cmd := exec.Command("tshark",
        "-r", r.pcapPath,
        "-o", "tls.keylog_file:"+r.keylogPath,
        "-w", "decrypted.pcap",
    )
    return cmd.Run()
}
```

**Option B: Go 네이티브 구현** (의존성 없음, 복잡)
```go
// crypto/tls 패키지 활용
// keylog 파일 파싱 → TLS 세션 키 추출 → 수동 복호화
// 복잡도 높음, 시간 소요 예상
```

**권장**: Option A (tshark 의존) → 추후 Option B로 마이그레이션

### 3. HTTP/2 파서 (`internal/protocol/http2/`)

```go
package http2

import (
    "golang.org/x/net/http2/hpack"
    "github.com/google/gopacket/layers"
)

type Parser struct {
    hpackDecoder *hpack.Decoder
}

func NewParser() *Parser {
    return &Parser{
        hpackDecoder: hpack.NewDecoder(4096, nil), // Dynamic table size
    }
}

func (p *Parser) ParseHTTP2Layer(layer *layers.HTTP2) (*model.Frame, error) {
    frame := &model.Frame{
        Type:     layer.Type.String(),
        StreamID: int(layer.StreamID),
        Length:   int(layer.Length),
        Flags:    parseFlags(layer.Flags),
    }
    
    // 타입별 파싱
    switch layer.Type {
    case layers.HTTP2FrameHeaders:
        headers, err := p.parseHeaders(layer.Payload)
        if err != nil {
            return nil, err
        }
        frame.Headers = headers
        
    case layers.HTTP2FrameData:
        frame.RawPayload = layer.Payload
        
    // ... 다른 타입들
    }
    
    return frame, nil
}

func (p *Parser) parseHeaders(payload []byte) (map[string]string, error) {
    // HPACK 디코딩
    headers := make(map[string]string)
    
    decoder := hpack.NewDecoder(4096, func(f hpack.HeaderField) {
        headers[f.Name] = f.Value
    })
    
    _, err := decoder.Write(payload)
    return headers, err
}

func parseFlags(flags byte) map[string]bool {
    return map[string]bool{
        "END_STREAM":  flags&0x01 != 0,
        "END_HEADERS": flags&0x04 != 0,
        "PADDED":      flags&0x08 != 0,
        "PRIORITY":    flags&0x20 != 0,
    }
}
```

### 4. 페이로드 파서 (`internal/parser/`)

#### 파서 인터페이스
```go
package parser

import "your-module/internal/model"

type PayloadParser interface {
    Name() string
    CanParse(frame *model.Frame) bool
    Parse(frame *model.Frame) (*model.ParsedPayload, error)
}
```

#### JSON 파서
```go
package parser

import (
    "encoding/json"
    "bytes"
)

type JSONParser struct{}

func (p *JSONParser) Name() string {
    return "json"
}

func (p *JSONParser) CanParse(frame *model.Frame) bool {
    ct := frame.Headers["content-type"]
    return strings.Contains(ct, "application/json")
}

func (p *JSONParser) Parse(frame *model.Frame) (*model.ParsedPayload, error) {
    var data interface{}
    err := json.Unmarshal(frame.RawPayload, &data)
    if err != nil {
        return nil, err
    }
    
    // Pretty-print for HTML
    var buf bytes.Buffer
    json.Indent(&buf, frame.RawPayload, "", "  ")
    
    return &model.ParsedPayload{
        Type: "json",
        Data: data,
        DisplayHTML: fmt.Sprintf(
            `<pre class="json-payload"><code>%s</code></pre>`,
            html.EscapeString(buf.String()),
        ),
    }, nil
}
```

#### SSE 파서 (JSON 중첩 파싱)
```go
package parser

type SSEParser struct{}

func (p *SSEParser) CanParse(frame *model.Frame) bool {
    ct := frame.Headers["content-type"]
    return strings.Contains(ct, "text/event-stream")
}

func (p *SSEParser) Parse(frame *model.Frame) (*model.ParsedPayload, error) {
    events := []model.SSEEvent{}
    
    lines := bytes.Split(frame.RawPayload, []byte("\n"))
    var currentEvent model.SSEEvent
    
    for _, line := range lines {
        str := string(line)
        
        if strings.HasPrefix(str, "event:") {
            currentEvent.Event = strings.TrimSpace(str[6:])
        } else if strings.HasPrefix(str, "data:") {
            dataStr := strings.TrimSpace(str[5:])
            
            // ✅ JSON 중첩 파싱 시도
            var jsonData interface{}
            if err := json.Unmarshal([]byte(dataStr), &jsonData); err == nil {
                currentEvent.Data = jsonData
            } else {
                currentEvent.Data = dataStr
            }
        } else if strings.HasPrefix(str, "id:") {
            currentEvent.ID = strings.TrimSpace(str[3:])
        } else if str == "" {
            events = append(events, currentEvent)
            currentEvent = model.SSEEvent{}
        }
    }
    
    return &model.ParsedPayload{
        Type: "sse",
        Data: events,
        DisplayHTML: buildSSEHTML(events),
    }, nil
}

func buildSSEHTML(events []model.SSEEvent) string {
    var html strings.Builder
    html.WriteString(`<div class="sse-events">`)
    
    for _, event := range events {
        html.WriteString(fmt.Sprintf(
            `<div class="sse-event">
                <span class="event-type">%s</span>
                <pre class="event-data">%v</pre>
            </div>`,
            event.Event,
            formatData(event.Data),
        ))
    }
    
    html.WriteString(`</div>`)
    return html.String()
}

func formatData(data interface{}) string {
    if m, ok := data.(map[string]interface{}); ok {
        b, _ := json.MarshalIndent(m, "", "  ")
        return string(b)
    }
    return fmt.Sprintf("%v", data)
}
```

#### 파서 레지스트리
```go
package parser

type Registry struct {
    parsers []PayloadParser
}

func NewRegistry() *Registry {
    return &Registry{
        parsers: []PayloadParser{
            &JSONParser{},
            &SSEParser{},
            &CookieParser{},
            &URLEncodedParser{},
            &RawParser{}, // fallback
        },
    }
}

func (r *Registry) Parse(frame *model.Frame) *model.ParsedPayload {
    for _, parser := range r.parsers {
        if parser.CanParse(frame) {
            if payload, err := parser.Parse(frame); err == nil {
                return payload
            }
        }
    }
    
    // Fallback
    return &model.ParsedPayload{
        Type: "raw",
        Data: frame.RawPayload,
        DisplayHTML: fmt.Sprintf("<pre>%s</pre>", hex.Dump(frame.RawPayload)),
    }
}
```

### 5. CLI (`cmd/http2-analyzer/main.go`)

```go
package main

import (
    "flag"
    "fmt"
    "os"
)

func main() {
    // 서브커맨드 정의
    extractCmd := flag.NewFlagSet("extract", flag.ExitOnError)
    extractFilter := extractCmd.String("filter", "", "BPF filter")
    extractOutput := extractCmd.String("output", "capture.json", "Output JSON")
    
    renderCmd := flag.NewFlagSet("render", flag.ExitOnError)
    renderOutput := renderCmd.String("output", "report.html", "Output HTML")
    
    // ... 더 많은 커맨드
    
    if len(os.Args) < 2 {
        fmt.Println("Usage: http2-analyzer <command> [options]")
        os.Exit(1)
    }
    
    switch os.Args[1] {
    case "extract":
        extractCmd.Parse(os.Args[2:])
        runExtract(extractCmd.Args(), *extractFilter, *extractOutput)
        
    case "render":
        renderCmd.Parse(os.Args[2:])
        runRender(extractCmd.Args()[0], *renderOutput)
        
    default:
        fmt.Printf("Unknown command: %s\n", os.Args[1])
        os.Exit(1)
    }
}

func runExtract(args []string, filter, output string) {
    if len(args) < 2 {
        fmt.Println("Usage: extract <pcap> <keylog>")
        os.Exit(1)
    }
    
    pcapPath := args[0]
    keylogPath := args[1]
    
    // 1. PCAP 읽기 + TLS 복호화
    reader := capture.NewReader(pcapPath, keylogPath, filter)
    packets, err := reader.ReadAndDecrypt()
    if err != nil {
        log.Fatal(err)
    }
    
    // 2. HTTP/2 파싱
    analyzer := http2.NewParser()
    capture := analyzer.ParsePackets(packets)
    
    // 3. 페이로드 파싱
    parserRegistry := parser.NewRegistry()
    for _, stream := range capture.Streams {
        for _, frame := range stream.Frames {
            if len(frame.RawPayload) > 0 {
                frame.ParsedPayload = parserRegistry.Parse(frame)
            }
        }
    }
    
    // 4. JSON 저장
    if err := export.SaveJSON(capture, output); err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("✓ Saved to %s\n", output)
}

func runRender(jsonPath, htmlOutput string) {
    // JSON 로드
    capture, err := export.LoadJSON(jsonPath)
    if err != nil {
        log.Fatal(err)
    }
    
    // HTML 생성
    if err := render.GenerateHTML(capture, htmlOutput); err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("✓ Rendered to %s\n", htmlOutput)
}
```

### 6. HTML 템플릿 (`internal/render/`)

#### Go html/template 사용
```go
package render

import (
    "html/template"
    "os"
)

func GenerateHTML(capture *model.Capture, outputPath string) error {
    tmpl, err := template.ParseFiles("internal/render/templates/report.html.tmpl")
    if err != nil {
        return err
    }
    
    f, err := os.Create(outputPath)
    if err != nil {
        return err
    }
    defer f.Close()
    
    return tmpl.Execute(f, capture)
}
```

#### 템플릿 파일 (`report.html.tmpl`)
```html
<!DOCTYPE html>
<html>
<head>
    <title>HTTP/2 Analysis Report</title>
    <script src="https://d3js.org/d3.v7.min.js"></script>
    <style>
        /* CSS 스타일 */
    </style>
</head>
<body>
    <h1>HTTP/2 Traffic Analysis</h1>
    
    <div class="metadata">
        <p>Source: {{.Metadata.SourceFile}}</p>
        <p>Streams: {{.Metadata.TotalStreams}}</p>
        <p>Analyzed: {{.Metadata.AnalyzedTime}}</p>
    </div>
    
    <div id="app">
        <!-- JavaScript로 렌더링 -->
    </div>
    
    <script>
        // Capture 데이터를 JSON으로 임베드
        const captureData = {{.ToJSON}};
        
        // D3.js로 시각화
        // ... (이전 설계와 동일)
    </script>
</body>
</html>
```

---

## 📊 성능 최적화 전략

### 1. 메모리 효율
```go
// 스트리밍 방식 패킷 처리
func (r *Reader) ReadStream(handler func(gopacket.Packet)) error {
    packetSource := gopacket.NewPacketSource(handle, handle.LinkType())
    
    for packet := range packetSource.Packets() {
        handler(packet) // 메모리에 쌓지 않고 바로 처리
    }
    
    return nil
}
```

### 2. 동시성 활용
```go
// 병렬 페이로드 파싱
func (r *Registry) ParseConcurrent(frames []*model.Frame) {
    var wg sync.WaitGroup
    
    for _, frame := range frames {
        wg.Add(1)
        go func(f *model.Frame) {
            defer wg.Done()
            f.ParsedPayload = r.Parse(f)
        }(frame)
    }
    
    wg.Wait()
}
```

### 3. JSON 직렬화 최적화
```go
// encoding/json 대신 jsoniter 사용 (3~5배 빠름)
import jsoniter "github.com/json-iterator/go"

var json = jsoniter.ConfigCompatibleWithStandardLibrary

func SaveJSON(capture *model.Capture, path string) error {
    f, _ := os.Create(path)
    defer f.Close()
    
    encoder := json.NewEncoder(f)
    encoder.SetIndent("", "  ")
    return encoder.Encode(capture)
}
```

---

## 🔄 필터링 구현

### 1단계: BPF 필터 (CLI)
```go
// Go의 pcap 라이브러리가 BPF 지원
handle.SetBPFFilter("host 192.168.1.100 and port 443")
```

### 2단계: Display 필터 (Wireshark 스타일)
```go
// pkg/filter/display_filter.go
type DisplayFilter struct {
    expression string
}

func (f *DisplayFilter) Match(frame *model.Frame) bool {
    // "http2.streamid == 573" 파싱
    // "ip.src == 192.168.1.1" 파싱
    // AST 기반 필터 엔진 구현
    
    // 간단 버전:
    if strings.Contains(f.expression, "streamid") {
        // Extract stream ID from expression
        // Compare with frame.StreamID
    }
    
    return true
}
```

---

## 📦 의존성

### go.mod
```go
module github.com/yourusername/http2-analyzer

go 1.25

require (
    github.com/google/gopacket v1.1.19
    golang.org/x/net v0.17.0  // http2/hpack
    github.com/json-iterator/go v1.1.12
    github.com/spf13/cobra v1.8.0  // CLI 프레임워크 (옵션)
)
```

---

## 🚀 다음 단계

피드백을 모두 반영했습니다:
- ✅ **언어**: Go 기반 설계
- ✅ **SSE 파싱**: JSON 중첩 파싱 지원
- ✅ **Cookie 마스킹**: 없음
- ✅ **Stream 완료**: END_STREAM 플래그만 사용
- ✅ **Frame 번호**: Global + Stream-local 모두 표시

**남은 결정 사항**:
1. **HTML JSON 임베드 vs 별도 fetch**: 어느 방식을 선호하시나요?
   - A: HTML에 JSON 직접 임베드 (단순, 단일 파일)
   - B: HTML과 JSON 분리, fetch로 로드 (대용량 처리 유리)

2. **TLS 복호화**: tshark 의존 vs Go 네이티브?
   - A: tshark 활용 (빠른 구현)
   - B: Go 직접 구현 (의존성 제거, 복잡)

답변 주시면 최종 설계 문서와 implementation plan을 작성하겠습니다!
