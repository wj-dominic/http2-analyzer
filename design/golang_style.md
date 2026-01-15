# Idiomatic Go Code Guidelines for HTTP/2 Analyzer

## 📋 개요

이 프로젝트는 **Go 1.25** 기반으로 개발하며, **Idiomatic Go** 코드 스타일을 엄격히 준수합니다.

---

## 🎯 핵심 원칙

### 1. Accept interfaces, return structs
```go
// ❌ Bad: 인터페이스 반환
func NewParser() PayloadParser {
    return &JSONParser{}
}

// ✅ Good: 구체 타입 반환
func NewParser() *JSONParser {
    return &JSONParser{}
}

// ✅ Good: 인터페이스는 매개변수로
func Process(parser PayloadParser, data []byte) error {
    return parser.Parse(data)
}
```

### 2. Error handling
```go
// ❌ Bad: 에러 무시
data, _ := os.ReadFile("file.txt")

// ✅ Good: 명시적 에러 처리
data, err := os.ReadFile("file.txt")
if err != nil {
    return fmt.Errorf("reading file: %w", err)
}

// ✅ Good: 에러 래핑 (%w 사용)
if err := processData(data); err != nil {
    return fmt.Errorf("processing data: %w", err)
}
```

### 3. 생성자 패턴
```go
// ✅ Good: New prefix + 포인터 반환
func NewCapture() *Capture {
    return &Capture{
        Streams:  make(map[int]*Stream),
        Metadata: CaptureMetadata{},
    }
}

// ✅ Good: 옵션 패턴 (복잡한 초기화)
type Option func(*Parser)

func WithFilter(filter string) Option {
    return func(p *Parser) {
        p.filter = filter
    }
}

func NewParser(opts ...Option) *Parser {
    p := &Parser{
        streams: make(map[int]*Stream),
    }
    for _, opt := range opts {
        opt(p)
    }
    return p
}
```

### 4. 메서드 리시버
```go
// ✅ Good: 값 리시버 (작은 struct, 불변)
type Point struct {
    X, Y int
}

func (p Point) String() string {
    return fmt.Sprintf("(%d, %d)", p.X, p.Y)
}

// ✅ Good: 포인터 리시버 (수정, 큰 struct)
type Parser struct {
    streams map[int]*Stream
    count   int
}

func (p *Parser) AddStream(s *Stream) {
    p.streams[s.ID] = s
    p.count++
}
```

### 5. Interface 정의
```go
// ✅ Good: 작은 인터페이스 (1~3 메서드)
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Closer interface {
    Close() error
}

// ✅ Good: 인터페이스 조합
type ReadCloser interface {
    Reader
    Closer
}

// ❌ Bad: 큰 인터페이스 (5개 이상 메서드)
type HugeInterface interface {
    MethodA()
    MethodB()
    MethodC()
    MethodD()
    MethodE()
}
```

### 6. Context 사용
```go
// ✅ Good: context.Context는 첫 번째 매개변수
func ParsePackets(ctx context.Context, pcapPath string) error {
    for {
        select {
        case <-ctx.Done():
            return ctx.Err()
        default:
            // 처리 로직
        }
    }
}
```

### 7. 패키지 구조
```go
// ✅ Good: internal 패키지 (외부 노출 방지)
internal/
    parser/
        parser.go      // 공개 API
        json.go        // 내부 구현
        sse.go         // 내부 구현
        
// ✅ Good: pkg 패키지 (재사용 가능)
pkg/
    filter/
        filter.go      // 공개 라이브러리
```

### 8. 에러 타입
```go
// ✅ Good: 센티널 에러
var (
    ErrNotFound    = errors.New("not found")
    ErrInvalidType = errors.New("invalid type")
)

// ✅ Good: 커스텀 에러 타입
type ParseError struct {
    Field string
    Err   error
}

func (e *ParseError) Error() string {
    return fmt.Sprintf("parsing field %s: %v", e.Field, e.Err)
}

func (e *ParseError) Unwrap() error {
    return e.Err
}
```

### 9. 동시성
```go
// ✅ Good: sync.WaitGroup 사용
func ParseConcurrent(frames []*Frame) {
    var wg sync.WaitGroup
    
    for _, frame := range frames {
        wg.Add(1)
        go func(f *Frame) {
            defer wg.Done()
            // 처리
        }(frame)
    }
    
    wg.Wait()
}

// ✅ Good: errgroup 사용 (에러 수집)
import "golang.org/x/sync/errgroup"

func ParseWithErrors(ctx context.Context, frames []*Frame) error {
    g, ctx := errgroup.WithContext(ctx)
    
    for _, frame := range frames {
        frame := frame // 클로저 캡처
        g.Go(func() error {
            return processFrame(ctx, frame)
        })
    }
    
    return g.Wait()
}
```

### 10. 테스트
```go
// ✅ Good: 테이블 주도 테스트
func TestParseJSON(t *testing.T) {
    tests := []struct {
        name    string
        input   []byte
        want    interface{}
        wantErr bool
    }{
        {
            name:    "valid json",
            input:   []byte(`{"key": "value"}`),
            want:    map[string]interface{}{"key": "value"},
            wantErr: false,
        },
        {
            name:    "invalid json",
            input:   []byte(`{invalid}`),
            want:    nil,
            wantErr: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := parseJSON(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("parseJSON() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if !reflect.DeepEqual(got, tt.want) {
                t.Errorf("parseJSON() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

---

## 🚀 Go 1.25 특화 기능 활용

### 1. Range over func (Go 1.23+)
```go
// ✅ Good: Iterator 패턴
func (c *Capture) AllFrames() iter.Seq[*Frame] {
    return func(yield func(*Frame) bool) {
        for _, stream := range c.Streams {
            for _, frame := range stream.Frames {
                if !yield(frame) {
                    return
                }
            }
        }
    }
}

// 사용
for frame := range capture.AllFrames() {
    fmt.Println(frame.Type)
}
```

### 2. 개선된 Type Parameters
```go
// ✅ Good: Generic constraint
type Parsable interface {
    []byte | string
}

func Parse[T Parsable](data T) (*ParsedPayload, error) {
    // ...
}
```

### 3. Structured Logging (slog)
```go
import "log/slog"

// ✅ Good: 구조화된 로그
func (p *Parser) Parse(data []byte) error {
    slog.Info("parsing started",
        "size", len(data),
        "type", "http2",
    )
    
    if err := p.parse(data); err != nil {
        slog.Error("parsing failed",
            "error", err,
            "size", len(data),
        )
        return err
    }
    
    return nil
}
```

---

## 📦 프로젝트별 컨벤션

### 패키지 이름
- 소문자, 단수형
- 밑줄(_) 사용 금지
- 짧고 명확하게

```go
✅ parser, capture, export
❌ http2_parser, captures, exporters
```

### 파일 이름
- 소문자, 밑줄 허용
- 테스트: `_test.go`
- 예제: `_example_test.go`

```go
✅ parser.go, json_parser.go, parser_test.go
```

### 변수 이름
- camelCase
- 짧은 스코프 = 짧은 이름
- 긴 스코프 = 설명적 이름

```go
// ✅ Good
for i, frame := range frames {
    // i는 짧은 스코프
}

var globalConfiguration *Config  // 긴 스코프, 설명적
```

### 상수
- CamelCase (공개) 또는 camelCase (비공개)
- 그룹화 시 const 블록 사용

```go
const (
    FrameTypeData    = 0x00
    FrameTypeHeaders = 0x01
    FrameTypeSettings = 0x04
)
```

---

## ✅ 체크리스트

구현 시 다음 항목을 확인:

- [ ] 모든 exported 식별자에 godoc 주석
- [ ] 에러는 항상 처리 (최소한 로그)
- [ ] 인터페이스는 작게 (1~3 메서드)
- [ ] Accept interfaces, return structs
- [ ] 포인터 리시버 vs 값 리시버 적절히 선택
- [ ] context.Context는 첫 번째 매개변수
- [ ] 테이블 주도 테스트 작성
- [ ] `go vet`, `golangci-lint` 통과
- [ ] `gofmt` 자동 적용

---

## 🔧 개발 도구 설정

### .golangci.yml
```yaml
linters:
  enable:
    - gofmt
    - govet
    - errcheck
    - staticcheck
    - unused
    - gosimple
    - stylecheck
    - revive

linters-settings:
  revive:
    rules:
      - name: exported
        severity: warning
      - name: var-naming
        severity: warning
```

### Makefile
```makefile
.PHONY: lint
lint:
	golangci-lint run ./...

.PHONY: test
test:
	go test -v -race -cover ./...

.PHONY: fmt
fmt:
	go fmt ./...
	goimports -w .
```

---

*이 가이드를 따라 일관성 있고 유지보수 가능한 Go 코드를 작성합니다.* 🎯
