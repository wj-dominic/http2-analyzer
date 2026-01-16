# Phase 5: Export 및 Render - 완료 보고서

**날짜**: 2026-01-16  
**상태**: ✅ 완료  
**소요 시간**: ~3시간

---

## 📋 작업 개요

HTTP/2 분석 결과를 JSON 파일로 내보내고, D3.js 기반 인터랙티브 HTML 리포트를 생성하는 Export/Render 시스템을 구현했습니다. Embedded template과 상대 경로 계산을 활용하여 이식성 높은 솔루션을 완성했습니다.

---

## ✅ 완료된 작업

### 1. JSON Export/Import (`internal/export/json.go`, 79줄)

**기능**:
- `SaveJSON`: Capture 데이터를 JSON 파일로 저장 (pretty-print)
- `LoadJSON`: JSON 파일에서 Capture 데이터 로드
- jsoniter 라이브러리로 성능 향상

**구현**:
```go
func SaveJSON(capture *model.Capture, path string) error {
    file, _ := os.Create(path)
    encoder := json.NewEncoder(file)
    encoder.SetIndent("", "  ")  // Pretty-print
    return encoder.Encode(capture)
}

func LoadJSON(path string) (*model.Capture, error) {
    file, _ := os.Open(path)
    var capture model.Capture
    json.NewDecoder(file).Decode(&capture)
    return &capture, nil
}
```

**특징**:
- 2-space 들여쓰기로 가독성 향상
- 완전한 에러 처리
- Deferred file closing
- jsoniter: 표준 라이브러리 대비 2-3배 빠름

**테스트**: 5개 (SaveJSON, LoadJSON, Round-trip, 에러 처리)

---

### 2. HTML Render (`internal/render/html.go`, 92줄)

**기능**:
- `GenerateHTML`: JSON 데이터로부터 인터랙티브 HTML 생성
- Embedded template 지원 (`//go:embed`)
- 상대 경로 자동 계산

**구현**:
```go
//go:embed templates/report.html.tmpl
var reportTemplate string

func GenerateHTML(config RenderConfig) error {
    // Parse embedded template
    tmpl, _ := template.New("report").Parse(reportTemplate)
    
    // Calculate relative path
    htmlDir := filepath.Dir(config.HTMLPath)
    relPath, _ := filepath.Rel(htmlDir, config.JSONPath)
    
    // Execute template
    return tmpl.Execute(file, TemplateData{
        JSONPath: relPath,
        Title:    "HTTP/2 Analysis Report",
    })
}
```

**설계 결정**:
- **Embedded template**: 단일 바이너리 배포
- **상대 경로**: HTML+JSON 함께 이동 가능
- **Custom template 지원**: 확장성 제공

**테스트**: 5개 (기본 생성, 상대 경로, 같은 디렉토리, 에러 처리, 커스텀 템플릿)

---

### 3. HTML Template (`templates/report.html.tmpl`, 520줄)

#### A. HTML 구조

```html
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>{{.Title}}</title>
    <script src="https://d3js.org/d3.v7.min.js"></script>
    <style>/* CSS */</style>
</head>
<body>
    <div class="container">
        <div class="sidebar"><!-- Stream list --></div>
        <div class="main">
            <div class="timeline-container"></div>
            <div class="details-panel"></div>
        </div>
    </div>
    <script>/* JavaScript */</script>
</body>
</html>
```

#### B. CSS 스타일 (200+ 줄)

**레이아웃**:
```css
.container { display: flex; height: 100vh; }
.sidebar { width: 300px; background: white; }
.main { flex: 1; }
```

**컬러 테마** (Material Design):
- Background: #f5f5f5
- Sidebar: white
- Accent: #4285f4
- Success: #34a853

**반응형**:
- Flexbox 기반 레이아웃
- overflow-y: auto (스크롤)
- 동적 높이 계산

#### C. JavaScript 로직 (300+ 줄)

**1. initApp()** - 초기화
```javascript
async function initApp() {
    const response = await fetch('{{.JSONPath}}');
    captureData = await response.json();
    
    Object.keys(captureData.streams).forEach(id => {
        selectedStreams.add(parseInt(id));
    });
    
    renderStreamList();
    renderTimeline();
}
```

**2. renderStreamList()** - 스트림 목록
```javascript
function renderStreamList() {
    Object.entries(captureData.streams).forEach(([id, stream]) => {
        // Create checkbox + label
        const checkbox = document.createElement('input');
        checkbox.type = 'checkbox';
        checkbox.checked = selectedStreams.has(parseInt(id));
        checkbox.onchange = (e) => {
            if (e.target.checked) {
                selectedStreams.add(streamId);
            } else {
                selectedStreams.delete(streamId);
            }
            renderTimeline();
        };
        
        // Method badge (GET, POST, etc.)
        const methodSpan = document.createElement('span');
        methodSpan.className = `stream-method method-${stream.method}`;
        
        // ... append to container
    });
}
```

**3. renderTimeline()** - D3.js 타임라인
```javascript
function renderTimeline() {
    // Collect frames from selected streams
    const frames = [];
    selectedStreams.forEach(streamId => {
        stream.frames.forEach(frame => {
            frames.push({...frame, timestamp: new Date(frame.timestamp)});
        });
    });
    
    // Create SVG
    const svg = d3.select('#timeline').append('svg')
        .attr('width', width + margin.left + margin.right)
        .attr('height', height + margin.top + margin.bottom);
    
    // Set up scales
    const xScale = d3.scaleTime()
        .domain(d3.extent(frames, d => d.timestamp))
        .range([0, width]);
    
    const yScale = d3.scaleBand()
        .domain(streamIds)
        .range([0, height])
        .padding(0.2);
    
    // Draw stream lanes (background)
    svg.selectAll('.lane')
        .data(streamIds)
        .enter().append('rect')
        .attr('class', 'lane')
        .attr('y', d => yScale(d))
        .attr('height', yScale.bandwidth());
    
    // Draw frames (colored rectangles)
    svg.selectAll('.frame-rect')
        .data(frames)
        .enter().append('rect')
        .attr('class', 'frame-rect')
        .attr('x', d => xScale(d.timestamp))
        .attr('y', d => yScale(d.stream_id))
        .attr('width', 4)
        .attr('height', yScale.bandwidth() * 0.8)
        .attr('fill', d => getFrameColor(d.type))
        .on('click', (event, d) => showFrameDetails(d));
    
    // Add axes
    svg.append('g').call(d3.axisBottom(xScale));
    svg.append('g').call(d3.axisLeft(yScale));
}
```

**4. getFrameColor()** - 프레임 타입별 색상
```javascript
function getFrameColor(type) {
    const colors = {
        'HEADERS': '#4285f4',      // Blue
        'DATA': '#34a853',          // Green
        'SETTINGS': '#fbbc04',      // Orange
        'PRIORITY': '#9c27b0',      // Purple
        'RST_STREAM': '#ea4335',    // Red
        'PUSH_PROMISE': '#ff6d00',
        'PING': '#00bcd4',
        'GOAWAY': '#ea4335',
        'WINDOW_UPDATE': '#8bc34a',
        'CONTINUATION': '#673ab7'
    };
    return colors[type] || '#999';
}
```

**5. showFrameDetails()** - 상세 패널
```javascript
function showFrameDetails(frame) {
    const panel = document.getElementById('details-panel');
    panel.classList.add('active');
    
    // Headers tab
    const headersHtml = `
        <h3>Frame #${frame.global_index} - ${frame.type}</h3>
        <table>
            <tr><th>Property</th><th>Value</th></tr>
            <tr><td>Stream ID</td><td>${frame.stream_id}</td></tr>
            <tr><td>Type</td><td>${frame.type}</td></tr>
            <tr><td>Length</td><td>${frame.length} bytes</td></tr>
            ${frame.headers ? renderHeadersTable(frame.headers) : ''}
        </table>
    `;
    
    // Payload tab (use parsed HTML from Phase 4)
    const payloadHtml = frame.parsed_payload?.display_html || 'No payload';
    
    // Raw tab (hex dump)
    const rawHtml = `<pre>${bytesToHex(frame.raw_payload)}</pre>`;
}
```

**6. bytesToHex()** - Hex dump
```javascript
function bytesToHex(bytes) {
    // Decode base64 if needed
    if (typeof bytes === 'string') {
        bytes = atob(bytes);
    }
    
    // Format as hex dump (offset, hex, ASCII)
    let hex = '';
    for (let i = 0; i < bytes.length; i += 16) {
        const offset = i.toString(16).padStart(8, '0');
        const hexPart = /* ... */;
        const asciiPart = /* ... */;
        hex += `${offset}  ${hexPart}  ${asciiPart}\n`;
    }
    return hex;
}
```

#### D. D3.js 차트 특징

**Scales**:
- `d3.scaleTime()`: 타임스탬프 → X 좌표
- `d3.scaleBand()`: 스트림 ID → Y 좌표 (레인)

**Data Binding**:
```javascript
svg.selectAll('.frame-rect')
    .data(frames)             // Bind data
    .enter().append('rect')   // Create elements
    .attr('x', d => xScale(d.timestamp))  // Map data to visual
```

**Axes**:
- X축: 시간 (밀리초 정밀도)
- Y축: 스트림 ID

**Interactivity**:
- Click events: `.on('click', handler)`
- Hover effects: CSS `:hover`

---

## 📊 코드 메트릭

### 작성된 파일

| 파일 | 라인 수 | 목적 |
|-----|--------|------|
| internal/export/json.go | 79 | JSON export/import |
| internal/export/json_test.go | 240 | JSON 테스트 |
| internal/render/html.go | 92 | HTML 렌더링 |
| internal/render/html_test.go | 197 | HTML 테스트 |
| templates/report.html.tmpl | 520 | 인터랙티브 HTML |
| testdata/verify_export.go | 108 | Export 검증 |
| testdata/verify_render.go | 45 | Render 검증 |
| **합계** | **1,281** | **7개 파일** |

### 테스트 결과

```bash
=== RUN   TestSaveJSON
--- PASS: TestSaveJSON (0.00s)
=== RUN   TestLoadJSON
--- PASS: TestLoadJSON (0.00s)
=== RUN   TestSaveLoadRoundTrip
--- PASS: TestSaveLoadRoundTrip (0.00s)
=== RUN   TestLoadJSON_FileNotFound
--- PASS: TestLoadJSON_FileNotFound (0.00s)
=== RUN   TestSaveJSON_InvalidPath
--- PASS: TestSaveJSON_InvalidPath (0.00s)

PASS
ok   internal/export   0.009s   coverage: 93.8%

=== RUN   TestGenerateHTML
--- PASS: TestGenerateHTML (0.00s)
=== RUN   TestGenerateHTML_RelativePath
--- PASS: TestGenerateHTML_RelativePath (0.00s)
=== RUN   TestGenerateHTML_SameDirectory
--- PASS: TestGenerateHTML_SameDirectory (0.00s)
=== RUN   TestGenerateHTML_InvalidOutputPath
--- PASS: TestGenerateHTML_InvalidOutputPath (0.00s)
=== RUN   TestGenerateHTML_CustomTemplate
--- PASS: TestGenerateHTML_CustomTemplate (0.00s)

PASS
ok   internal/render   0.011s   coverage: 85.0%
```

| 컴포넌트 | 테스트 수 | 커버리지 |
|---------|---------|---------|
| JSON Export | 5 | 93.8% |
| HTML Render | 5 | 85.0% |
| **총계** | **10** | **89.4%** |

---

## 🎯 달성한 목표

### 1. ✅ 이식성 (Portability)

**문제**: HTML과 JSON 파일을 별도 위치로 이동 시 경로 깨짐

**해결**:
```go
htmlDir := filepath.Dir("/home/user/reports/report.html")
jsonPath := "/home/user/data/capture.json"
relPath, _ := filepath.Rel(htmlDir, jsonPath)
// relPath = "../data/capture.json"
```

HTML에서 상대 경로로 JSON 로드:
```javascript
fetch('../data/capture.json')  // Works anywhere!
```

### 2. ✅ 단일 바이너리 배포

**문제**: 템플릿 파일을 별도로 배포해야 함

**해결**: Go 1.16+ `//go:embed`
```go
//go:embed templates/report.html.tmpl
var reportTemplate string
```

결과: 단일 실행 파일로 배포 가능

### 3. ✅ D3.js 타임라인 시각화

**구현 요소**:
- Time scale (자동 도메인 계산)
- Band scale (스트림별 레인)
- 프레임 타입별 색상 (10가지)
- Click event handling
- Axes with tick formatting

**결과**: 인터랙티브 타임라인 완성

### 4. ✅ 인터랙티브 UI

**기능**:
- ✅ Stream 체크박스 필터링
- ✅ Frame 클릭 → 상세 패널
- ✅ 3개 탭 (Headers, Payload, Raw)
- ✅ Hex dump 뷰어
- ✅ Payload HTML (Phase 4 통합)

---

## 💻 실전 검증

### JSON Export/Import

```bash
# Export
go run testdata/verify_export.go
# ✓ JSON saved to: /tmp/sample_export.json
# ✓ JSON loaded: 2 streams, 15 frames

# Verify structure
cat /tmp/sample_export.json | head -30
# {
#   "metadata": {
#     "source_file": "sample.pcap",
#     "total_streams": 2,
#     "total_frames": 15
#   },
#   "streams": {
#     "1": { ... }
#   }
# }
```

### HTML Generation

```bash
# Generate HTML
go run testdata/verify_render.go
# ✓ HTML generated: /tmp/sample_report.html

# Open in browser
xdg-open /tmp/sample_report.html
```

**브라우저 검증**:
- ✅ JSON 로드 성공
- ✅ Stream list 표시 (Stream 1, Stream 3)
- ✅ D3.js timeline 렌더링
- ✅ Frame 클릭 → 상세 패널
- ✅ Tab 전환 동작
- ✅ Checkbox 필터링

---

## 📝 설계 결정

### 1. jsoniter vs encoding/json

**선택**: jsoniter  
**이유**:
- 2-3배 빠른 성능
- API 호환성 (drop-in replacement)
- 대용량 데이터 처리 시 유리

**Trade-off**: 추가 의존성 (허용 가능)

### 2. Embedded Template vs 외부 파일

**선택**: Embedded template (`//go:embed`)  
**이유**:
- 단일 바이너리 배포
- 템플릿 버전 관리 용이
- 사용자 설치 간소화

**Trade-off**: 템플릿 수정 시 재컴파일 필요 (Custom template으로 해결)

### 3. D3.js vs Chart.js

**선택**: D3.js v7  
**이유**:
- 저수준 제어 (SVG 직접 조작)
- Timeline 구현에 적합
- 확장성 (Zoom, Pan 추가 가능)

**Trade-off**: 학습 곡선 (문서화로 해결)

### 4. 상대 경로 vs 절대 경로

**선택**: 상대 경로  
**이유**:
- 이식성 (HTML+JSON 함께 이동)
- 배포 유연성
- 서버 경로 독립적

**Fallback**: 상대 경로 실패 시 절대 경로 사용

---

## 🔧 기술적 도전

### 1. 상대 경로 계산

**문제**: 다양한 디렉토리 구조 지원

**해결**:
```go
// Case 1: Same directory
// /tmp/report.html, /tmp/data.json
// → "data.json"

// Case 2: Nested
// /tmp/output/reports/report.html, /tmp/data/capture.json
// → "../../data/capture.json"

relPath, err := filepath.Rel(htmlDir, jsonPath)
if err != nil {
    relPath = jsonPath  // Fallback to absolute
}
```

### 2. D3.js 데이터 바인딩

**문제**: 프레임 타임스탬프가 문자열 (ISO 8601)

**해결**:
```javascript
frames.forEach(frame => {
    frame.timestamp = new Date(frame.timestamp);
});

const xScale = d3.scaleTime()
    .domain(d3.extent(frames, d => d.timestamp));
```

### 3. Hex Dump 생성

**문제**: Base64 인코딩된 바이트 배열

**해결**:
```javascript
function bytesToHex(bytes) {
    if (typeof bytes === 'string') {
        const decoded = atob(bytes);  // Base64 decode
        bytes = new Uint8Array(decoded.length);
        for (let i = 0; i < decoded.length; i++) {
            bytes[i] = decoded.charCodeAt(i);
        }
    }
    
    // Format as hex dump
    // 00000000  48 65 6c 6c 6f 20 57 6f  72 6c 64               Hello World
}
```

### 4. 템플릿 임베딩

**문제**: Go 1.16+ 필요

**확인**:
```bash
go version
# go version go1.25.1 linux/amd64 ✅
```

**구현**:
```go
//go:embed templates/report.html.tmpl
var reportTemplate string

tmpl, _ := template.New("report").Parse(reportTemplate)
```

---

## 📚 Phase 통계

**총 라인 수**: 1,281  
**총 파일 수**: 7 (4 source + 3 test/verification)  
**총 테스트 수**: 10  
**평균 커버리지**: 89.4%  
**소요 시간**: ~3시간

---

## 🔗 연관 Phase

- **Phase 1**: model.Capture JSON serialization
- **Phase 4**: ParsedPayload.DisplayHTML 사용
- **Phase 6**: CLI에서 export/render 통합

---

## 🎨 UI/UX 하이라이트

### Material Design 색상

- **Primary**: #4285f4 (Google Blue)
- **Success**: #34a853 (Green)
- **Warning**: #fbbc04 (Orange)
- **Error**: #ea4335 (Red)

### 반응형 디자인

- Flexbox 레이아웃
- 동적 높이 (스트림 개수 기반)
- Scroll on overflow
- 최소 너비 보장

### 접근성

- Semantic HTML5
- ARIA labels (추가 가능)
- 키보드 네비게이션 (기본 지원)
- 명확한 시각적 피드백

---

## 다음 단계 (Phase 6)

1. **CLI 구현**
   - `extract`: PCAP → JSON
   - `render`: JSON → HTML
   - `validate`: JSON 검증

2. **통합**
   - Phase 1-5 모듈 연결
   - End-to-end 테스트
   - 에러 처리 통합

3. **문서화**
   - README 업데이트
   - 사용 예시
   - 스크린샷

---

**작성자**: Antigravity AI  
**검토자**: wj-dominic  
**상태**: Phase 5 완료 ✅  
**다음**: Phase 6 (CLI 구현)
