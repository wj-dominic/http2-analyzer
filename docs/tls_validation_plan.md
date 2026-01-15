# TLS 복호화 검증 계획

## 현재 구현 상태

### Phase 2A (완료됨)
- ✅ SSL Keylog 파싱
- ✅ 키 관리 (Client Random → Secret 매핑)
- ✅ 기본 에러 처리

### Phase 2A에서 **구현하지 않은** 것
- ❌ 실제 TLS 레코드 복호화
- ❌ HKDF 키 유도
- ❌ AES-GCM 복호화
- ❌ TLS 1.3 핸드셰이크 처리

---

## 실제 복호화 테스트 구현 방안

### 옵션 1: 단순 검증 (현재 구현 범위)
**목적**: 키가 올바르게 로드되고 조회되는지 확인  
**필요 데이터**:
- SSL keylog 파일
- Client Random 값

**테스트 내용**:
```go
// 이미 구현됨
func TestDecryptor_GetSecret(t *testing.T) {
    // keylog에서 키 로드
    // client random으로 secret 조회
    // secret이 올바른지 확인
}
```

**장점**: 이미 완료, 빠른 검증  
**단점**: 실제 복호화는 검증 못함

---

### 옵션 2: End-to-End 복호화 테스트 (권장)
**목적**: 실제 암호화된 TLS 레코드를 복호화  
**필요 데이터**:
1. SSL keylog (client random + secret)
2. 암호화된 TLS Application Data (hex)
3. 예상 평문 (복호화 결과)

**구현 단계**:

#### Step 1: TLS 레코드 파서 추가
```go
type TLSRecord struct {
    ContentType uint8
    Version     uint16
    Length      uint16
    Data        []byte
}

func ParseTLSRecord(data []byte) (*TLSRecord, error)
```

#### Step 2: HKDF 키 유도 구현
```go
import "golang.org/x/crypto/hkdf"

func (d *Decryptor) DeriveKeys(
    clientRandom []byte,
    serverRandom []byte,
) (encKey, authKey []byte, err error)
```

#### Step 3: AES-GCM 복호화 구현
```go
import "crypto/aes"
import "crypto/cipher"

func (d *Decryptor) DecryptApplicationData(
    encrypted []byte,
    clientRandom []byte,
    nonce []byte,
) ([]byte, error)
```

#### Step 4: End-to-End 테스트
```go
func TestDecryptor_RealPacket(t *testing.T) {
    // 1. 실제 Chrome에서 캡처한 데이터 사용
    keylog := `CLIENT_RANDOM ... secret`
    encryptedFrame := []byte{...} // hex
    expectedPlaintext := "GET /api HTTP/2"
    
    // 2. 복호화
    dec, _ := NewDecryptor(keylog)
    plaintext, err := dec.DecryptApplicationData(...)
    
    // 3. 검증
    assert.Equal(t, expectedPlaintext, string(plaintext))
}
```

**장점**: 실제 복호화 검증  
**단점**: 구현 시간 2-3시간, 복잡도 높음

---

### 옵션 3: 외부 도구 검증 (tshark 비교)
**목적**: tshark 복호화 결과와 비교  
**방법**:
1. 같은 PCAP + keylog를 tshark로 복호화
2. 우리 구현으로도 복호화
3. 결과 비교

**장점**: 신뢰도 높음  
**단점**: tshark 의존성

---

## 추천 방안

### Phase 2B: 실제 복호화 구현
**범위**:
1. ✅ TLS 레코드 파싱
2. ✅ HKDF 키 유도 (간단한 케이스만)
3. ✅ AES-GCM 복호화
4. ✅ End-to-end 테스트 1개

**예상 시간**: 2시간  
**의존성**: `golang.org/x/crypto`

**테스트 데이터 출처**:
- [TLS 1.3 test vectors](https://datatracker.ietf.org/doc/html/rfc8448) (RFC 8448)
- 또는 실제 Chrome에서 캡처

---

## 질문

1. **지금 바로 Phase 2B (실제 복호화)를 구현할까요?**
   - 장점: 완전한 검증
   - 단점: 시간 소요 (2시간)

2. **아니면 Phase 3 (PCAP/HTTP2)를 먼저 진행하고 나중에 통합할까요?**
   - 장점: 전체 흐름 먼저 완성
   - 단점: TLS 검증은 나중에

3. **RFC 8448 테스트 벡터를 사용할까요, 실제 패킷을 캡처할까요?**
   - RFC: 표준 준수 검증
   - 실제: 실용성 검증

---

**제 제안**: 
지금 Phase 2B를 구현하여 실제 복호화 테스트를 추가하는 것이 좋겠습니다.  
이유:
1. TLS는 전체 시스템의 기반
2. 나중에 디버깅하기 어려움
3. RFC 8448 테스트 벡터로 표준 준수 확인 가능

어떻게 진행할까요?
