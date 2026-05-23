# MaxPlus Relay

**AI API Relay** -- proxy ตัวกลางที่นั่งระหว่าง app กับ AI endpoints, failover อัตโนมัติ, circuit breaker, zero downtime.

An intelligent relay proxy that sits between your AI-powered apps and API endpoints. Automatic failover, circuit breaking, hot config reload, and a real-time web dashboard -- all in a single binary.

![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-green)
![Binary](https://img.shields.io/badge/Deploy-Single%20Binary-blue)

---

## ทำอะไรได้?

```
                         ┌─────────────────────────────────────────────────────┐
                         │              MaxPlus Relay                          │
                         │                                                     │
┌──────────────┐         │  ┌──────────┐   ┌───────────┐   ┌───────────────┐  │   ┌──────────────────┐
│ Claude Code  │────────▶│  │  Router   │──▶│ Failover  │──▶│ Circuit       │──│──▶│ Endpoint A       │
│ opencode     │         │  │ + Alias   │   │ Loop      │   │ Breaker       │  │   │ (weight: 100)    │
│ Hermes Agent │         │  └──────────┘   └───────────┘   └───────────────┘  │   └──────────────────┘
│ OpenClaw     │         │       │              │                │             │          │
│ Codex CLI    │         │       │         ถ้าพัง →          ถ้าพังซ้ำ →       │     ถ้าพัง ↓
└──────────────┘         │       │              │           หยุดส่งชั่วคราว    │   ┌──────────────────┐
                         │       ▼              ▼                │             │   │ Endpoint B       │
                         │  ┌──────────┐   ┌───────────┐   ┌───────────────┐  │   │ (weight: 90)     │
                         │  │ Health   │   │ Hot       │   │ Web           │  │   └──────────────────┘
                         │  │ Checker  │   │ Reload    │   │ Dashboard     │  │          │
                         │  └──────────┘   └───────────┘   └───────────────┘  │     ถ้าพัง ↓
                         │                                                     │   ┌──────────────────┐
                         └─────────────────────────────────────────────────────┘   │ Endpoint C       │
                                                                                   │ (weight: 70)     │
                                                                                   └──────────────────┘
```

### Features ทั้งหมด

- **Failover อัตโนมัติ** -- endpoint พัง ก็ลอง endpoint ถัดไปทันที ไม่ต้องรอ ไม่ต้องแก้ code ฝั่ง app
- **Circuit Breaker** -- endpoint ไหนพังซ้ำหลายครั้ง relay จะหยุดส่งไปชั่วคราว แล้วค่อยทดสอบใหม่ (closed -> open -> half-open -> closed)
- **Smart Error Classification** -- วิเคราะห์ error code อัตโนมัติ: 401/402 ไม่ retry (key ผิด/เครดิตหมด), 429 วิเคราะห์ว่าเป็น spend cap หรือ rate limit, 503/504 retry endpoint ถัดไป
- **Hot Config Reload** -- แก้ `config.yaml` แล้ว relay reload อัตโนมัติภายใน 5 วินาที ไม่ต้อง restart ไม่มี downtime
- **Web Dashboard** -- ดู live logs, endpoint health, metrics, circuit state ผ่าน browser แบบ real-time (SSE)
- **Multi-provider** -- MaxPlus AI, DeepSeek, OpenRouter, Anthropic, OpenAI, หรือ provider อะไรก็ได้ที่รองรับ Anthropic/OpenAI API format
- **Dual Protocol** -- รับ request ทั้ง Anthropic API format (`/v1/messages`) และ OpenAI API format (`/chat/completions`, `/responses`)
- **Model Aliases** -- ตั้งชื่อย่อได้ เช่น `opus` แทน `claude-opus-4-7`
- **Model Prefix** -- endpoint บาง pool ใช้ชื่อ model ต่างกัน (เช่น `aws/claude-opus-4-7`) relay จัดการ prefix ให้อัตโนมัติ
- **Graceful Shutdown** -- ปิด relay แบบ graceful: รอ request ที่ค้างอยู่ให้เสร็จก่อน
- **Streaming Support** -- รองรับ streaming response แบบ SSE flush ทีละ chunk
- **Panic Recovery** -- ถ้าเกิด panic ภายใน relay จะ recover แล้วส่ง error JSON กลับ ไม่ crash ทั้ง process
- **Request ID Tracking** -- ทุก request มี `X-Request-ID` สำหรับ trace logs
- **Environment Variable Expansion** -- ใช้ `${ENV_VAR}` ใน config ได้ เช่น `api_key: "${DEEPSEEK_API_KEY}"`
- **Single Binary** -- compile เสร็จได้ binary เดียว ไม่ต้อง install อะไรเพิ่ม

---

## Quick Start

### 1. Clone repo

```bash
git clone https://github.com/botnick/maxplus-relay.git
cd maxplus-relay
```

### 2. Build

```bash
go build -o maxplus-relay ./cmd/maxplus-relay
```

บน Windows:

```powershell
go build -o maxplus-relay.exe ./cmd/maxplus-relay
```

### 3. ตั้งค่า config

```bash
cp config.example.yaml config.yaml
```

แก้ `config.yaml` ตามต้องการ (ดูรายละเอียดด้านล่าง)

### 4. รัน relay

```bash
./maxplus-relay -config config.yaml
```

override listen address ได้ด้วย flag `-listen`:

```bash
./maxplus-relay -config config.yaml -listen 127.0.0.1:9090
```

### 5. ชี้ app มาที่ relay

ตั้ง environment variable ให้ app ชี้มาที่ relay:

```
ANTHROPIC_BASE_URL=http://127.0.0.1:8080
```

ไม่ต้องแก้ code ของ app เลย -- แค่เปลี่ยน base URL ก็ใช้ได้ทันที

---

## ตั้งค่า settings.json สำหรับแต่ละ App

แต่ละ app ที่ใช้ Anthropic API สามารถชี้มาที่ relay ได้โดยการตั้งค่า environment variable ผ่าน settings file ของแต่ละ app ดังนี้:

### Claude Code

ตั้งค่าใน `~/.claude/settings.json` (global) หรือ `.claude/settings.json` (project):

```json
{
  "env": {
    "ANTHROPIC_BASE_URL": "http://127.0.0.1:8080",
    "ANTHROPIC_API_KEY": "your-api-key"
  }
}
```

### opencode

ตั้งค่าใน `opencode.json`:

```json
{
  "provider": {
    "anthropic": {
      "apiKey": "your-api-key",
      "baseURL": "http://127.0.0.1:8080"
    }
  }
}
```

หรือตั้ง environment variable:

```bash
export ANTHROPIC_BASE_URL="http://127.0.0.1:8080"
export ANTHROPIC_API_KEY="your-api-key"
```

### Hermes Agent

ตั้ง environment variable ใน shell RC file (`.bashrc`, `.zshrc`):

```bash
export ANTHROPIC_BASE_URL="http://127.0.0.1:8080"
export ANTHROPIC_API_KEY="your-api-key"
```

หรือตั้งค่าใน config file ของ Hermes:

```json
{
  "anthropic": {
    "base_url": "http://127.0.0.1:8080",
    "api_key": "your-api-key"
  }
}
```

### OpenClaw

ตั้งค่าใน `.openclaw/config.json`:

```json
{
  "env": {
    "ANTHROPIC_BASE_URL": "http://127.0.0.1:8080",
    "ANTHROPIC_API_KEY": "your-api-key"
  }
}
```

### Codex CLI (OpenAI)

Codex CLI ใช้ OpenAI format -- relay รองรับทั้ง Anthropic และ OpenAI API format:

```bash
export OPENAI_BASE_URL="http://127.0.0.1:8080"
export OPENAI_API_KEY="your-api-key"
```

> **หมายเหตุ**: relay รับ request ทั้ง `/v1/messages` (Anthropic) และ `/chat/completions` + `/responses` (OpenAI) อัตโนมัติ ไม่ต้องตั้งค่าอะไรเพิ่ม -- relay จะ detect format จาก request path เอง

---

## Config อย่างละเอียด

config file ใช้ format YAML -- ทุก field รองรับ environment variable expansion ด้วย syntax `${ENV_VAR}` (relay จะ expand ตอน load)

ด้านล่างนี้คือ config reference ครบทุก section:

### `server` -- ตั้งค่า HTTP server

```yaml
server:
  listen: "127.0.0.1:8080"    # address:port ที่ relay จะเปิดรับ request
  read_timeout: 30s            # timeout สำหรับอ่าน request (default: 30s)
  write_timeout: 300s          # timeout สำหรับเขียน response (default: 300s, ตั้งสูงเพราะ streaming)
  idle_timeout: 120s           # timeout สำหรับ keep-alive connection ที่ idle (default: 120s)
  graceful_shutdown: 10s       # เวลาที่รอให้ request ค้างอยู่เสร็จตอน shutdown (default: 10s)
```

| Field | Default | คำอธิบาย |
|-------|---------|----------|
| `listen` | `127.0.0.1:8080` | address ที่ relay listen -- ใช้ `0.0.0.0:8080` ถ้าจะเปิดให้เข้าจากเครื่องอื่น |
| `read_timeout` | `30s` | ถ้า client ส่ง request ไม่ครบภายในเวลานี้ จะ timeout |
| `write_timeout` | `300s` | ตั้งสูงเพราะ AI response แบบ streaming อาจใช้เวลานานหลายนาที |
| `idle_timeout` | `120s` | keep-alive connection ที่ไม่มี traffic จะถูกปิดหลังเวลานี้ |
| `graceful_shutdown` | `10s` | ตอน relay ได้รับ SIGINT/SIGTERM จะรอให้ request ที่กำลังทำอยู่เสร็จก่อน ถ้าเกินเวลานี้จะ force close |

### `endpoints` -- กำหนด backend endpoints

```yaml
endpoints:
  native:
    base_url: "https://api.maxplus-ai.cc"
    weight: 100

  aws:
    base_url: "https://api.maxplus-ai.cc/claude-aws"
    weight: 90
    model_prefix: "aws/"

  mirror:
    base_url: "https://api.maxplus-ai.cc/mirrorpools"
    weight: 70

  deepseek:
    base_url: "https://api.deepseek.com"
    api_key: "${DEEPSEEK_API_KEY}"
    format: "openai"
    weight: 60

  openrouter:
    base_url: "https://openrouter.ai/api"
    api_key: "${OPENROUTER_API_KEY}"
    format: "openai"
    weight: 50
```

| Field | Required | Default | คำอธิบาย |
|-------|----------|---------|----------|
| `base_url` | YES | -- | URL ของ backend API เช่น `https://api.maxplus-ai.cc` |
| `weight` | no | `50` | ค่า priority -- weight สูงกว่าจะถูกลองก่อน เช่น weight 100 ลองก่อน weight 70 |
| `model_prefix` | no | `""` | prefix ที่จะเติมหน้าชื่อ model ตอนส่งไป endpoint นี้ เช่น `aws/` ทำให้ `claude-opus-4-7` กลายเป็น `aws/claude-opus-4-7` |
| `api_key` | no | `""` | API key สำหรับ endpoint นี้ -- ถ้าไม่ใส่ relay จะ forward key จาก request ของ client (header `x-api-key` หรือ `Authorization: Bearer`) |
| `format` | no | `"anthropic"` | protocol format: `"anthropic"` (ใช้ `/v1/messages`, header `x-api-key`) หรือ `"openai"` (ใช้ path เดิมจาก client, header `Authorization: Bearer`) |

**ทำไมต้องมี weight?** -- เวลา relay ได้รับ request จะเรียง endpoint ตาม weight จากมากไปน้อยแล้วลองทีละตัว endpoint ที่ weight สูงสุดจะถูกลองก่อน ถ้าพังค่อยข้ามไปตัวถัดไป

**ทำไมต้องมี model_prefix?** -- บาง provider ใช้ชื่อ model ที่ต่างจาก Anthropic ดั้งเดิม เช่น AWS Bedrock อาจต้องการ `aws/claude-opus-4-7` แทน `claude-opus-4-7` relay จะจัดการเติม prefix ให้อัตโนมัติ

**ทำไมต้องมี format?** -- provider อย่าง DeepSeek, OpenRouter ใช้ OpenAI-compatible API ไม่ใช่ Anthropic API ต้องบอก relay ว่าจะส่ง header `Authorization: Bearer` แทน `x-api-key` และใช้ path ของ client เดิมแทน `/v1/messages`

### `models` -- จับคู่ model กับ endpoints (shorthand format)

```yaml
models:
  claude-opus-4-7:    [native, aws, mirror]
  claude-opus-4-6:    [native, aws, mirror]
  claude-sonnet-4-6:  [native, aws, mirror]
  claude-sonnet-4-5:  [native, aws, mirror]
  claude-haiku-4-5:   [native, aws, mirror]
  gpt-5.5:            [native]
  gpt-5.4:            [native]
  gpt-5.4-mini:       [native]
```

`models` เป็น shorthand format: `map[string][]string` -- key คือชื่อ model, value คือ list ของ endpoint names ที่รองรับ model นั้น

**ทำงานยังไง?** -- ตอน load config relay จะ auto-convert `models` ไปเป็น `model_groups` ภายใน:

```
models:                                      model_groups:
  claude-opus-4-7: [native, aws, mirror]  →    claude-opus-4-7:
                                                  models:
                                                    - name: claude-opus-4-7
                                                      endpoints: [native]
                                                    - name: aws/claude-opus-4-7
                                                      endpoints: [aws]
                                                    - name: claude-opus-4-7
                                                      endpoints: [mirror]
```

สังเกตว่า endpoint `aws` มี `model_prefix: "aws/"` ดังนั้น relay จะเติม prefix ให้อัตโนมัติ -- `claude-opus-4-7` กลายเป็น `aws/claude-opus-4-7` เมื่อส่งไป endpoint `aws`

**ลำดับ endpoint ใน list สำคัญไหม?** -- ไม่สำคัญ relay จะเรียงตาม `weight` ของ endpoint ไม่ใช่ตามลำดับใน list

### `aliases` -- ชื่อย่อ

```yaml
aliases:
  opus: claude-opus-4-7
  sonnet: claude-sonnet-4-6
  haiku: claude-haiku-4-5
```

ตั้ง alias ให้ใช้ชื่อสั้นๆ ได้ -- เช่น ส่ง request ด้วย model `opus` relay จะ resolve เป็น `claude-opus-4-7` อัตโนมัติ

ข้อจำกัด: alias target ต้อง exist ใน `models` (หรือ `model_groups`) ไม่งั้น config validation จะ error

### `failover` -- ตั้งค่า retry strategy

```yaml
failover:
  max_retries: 3       # จำนวนครั้งสูงสุดที่จะลอง endpoint (default: 3)
  retry_delay: 100ms   # delay ก่อนลอง endpoint ถัดไป (default: 100ms)
```

| Field | Default | คำอธิบาย |
|-------|---------|----------|
| `max_retries` | `3` | จำนวน endpoint สูงสุดที่จะลอง ก่อนจะตอบ error กลับ client -- ถ้ามี endpoint 5 ตัว แต่ `max_retries: 3` จะลองแค่ 3 ตัวแรกที่ available |
| `retry_delay` | `100ms` | หน่วงเวลาก่อนลอง endpoint ถัดไป เพื่อไม่ให้ request ถล่มทุก endpoint พร้อมกันตอน outage |

**ทำไมมี retry_delay?** -- ป้องกัน thundering herd: ถ้า endpoint A พัง แล้ว relay ส่งไป B ทันทีเลย ถ้า B ก็กำลังโหลดหนัก อาจพังตามไปด้วย delay เล็กน้อยช่วยให้ endpoint มีเวลา recover

### `circuit_breaker` -- ป้องกันส่ง request ไป endpoint ที่พังซ้ำ

```yaml
circuit_breaker:
  failure_threshold: 3    # พังกี่ครั้งถึงจะเปิด circuit (default: 3)
  timeout: 30s            # รอนานเท่าไหร่ก่อนลองใหม่ (default: 30s)
```

| Field | Default | คำอธิบาย |
|-------|---------|----------|
| `failure_threshold` | `3` | endpoint ต้องพังกี่ครั้งติดต่อกันถึงจะ "เปิด circuit" (หยุดส่ง request ไป endpoint นั้น) |
| `success_threshold` | `2` | ตอน half-open ต้อง success กี่ครั้งถึงจะปิด circuit กลับ (ค่านี้ hardcode default 2, ยังไม่ expose ใน config file) |
| `timeout` | `30s` | หลัง circuit เปิดแล้ว รอนานเท่านี้ก่อนเปลี่ยนเป็น half-open เพื่อทดสอบ request ใหม่ |

**Circuit Breaker ทำงานยังไง?**

```
                     success
    ┌──────────────────────────────────┐
    │                                  │
    ▼           failure >= threshold   │     timeout หมด
┌────────┐    ─────────────────▶  ┌────────┐  ──────────▶  ┌───────────┐
│ CLOSED │                        │  OPEN  │               │ HALF-OPEN │
│ (ปกติ) │    ◀─────────────────  │ (หยุด) │  ◀──────────  │ (ทดสอบ)   │
└────────┘    success >= 2         └────────┘    failure     └───────────┘
```

1. **Closed (ปกติ)** -- relay ส่ง request ไป endpoint ตามปกติ ถ้า failure ถึง `failure_threshold` (default: 3 ครั้ง) จะเปลี่ยนเป็น Open
2. **Open (หยุดส่ง)** -- relay ไม่ส่ง request ไป endpoint นี้เลย ข้ามไป endpoint ถัดไปทันที รอจน `timeout` (default: 30s) หมดจะเปลี่ยนเป็น Half-Open
3. **Half-Open (ทดสอบ)** -- relay ส่ง request ทดสอบไป 1 ครั้ง (probe) ถ้า success ก็นับ success ถ้าสำเร็จครบ `success_threshold` (default: 2) ครั้ง จะกลับเป็น Closed ถ้า failure แม้แต่ครั้งเดียวจะกลับไป Open ทันที

### `health_check` -- ตรวจสุขภาพ endpoint อัตโนมัติ

```yaml
health_check:
  enabled: true       # เปิด/ปิด health check (default: false ถ้าไม่ได้ใส่)
  interval: 30s       # ตรวจทุกกี่วินาที (default: 30s)
```

| Field | Default | คำอธิบาย |
|-------|---------|----------|
| `enabled` | `false` | เปิดหรือปิด background health checker |
| `interval` | `30s` | ความถี่ในการตรวจ endpoint |
| `timeout` | `10s` | timeout ของ health check request แต่ละครั้ง |

**Health Checker ทำอะไร?**

- ส่ง `OPTIONS` request ไปที่ `/v1/messages` ของแต่ละ endpoint ทุกๆ `interval`
- ตรวจ HTTP status code:
  - `2xx-3xx` + latency < 2s = **HEALTHY** (reset circuit breaker ด้วย)
  - `2xx-3xx` + latency >= 2s = **DEGRADED** (ช้าแต่ยังใช้ได้)
  - `4xx` = **DEGRADED**
  - `5xx` หรือ connection error = **DOWN**
- ช่วยให้ circuit breaker recover เร็วขึ้น: ถ้า endpoint กลับมาใช้ได้ health checker จะ reset circuit ให้เลย ไม่ต้องรอให้มี request จริงมาทดสอบ

---

## Error Handling อย่างละเอียด

relay วิเคราะห์ error code จาก upstream endpoint แล้วตัดสินใจว่าจะ retry หรือหยุด ด้วย logic ดังนี้:

| HTTP Status | ความหมาย | Retry? | Action ที่ relay ทำ |
|-------------|----------|--------|---------------------|
| **401** | Unauthorized -- API key ไม่ถูกต้อง | NO | หยุดทันที ส่ง error กลับ client ตรงๆ (ไม่ retry เพราะ key ผิดส่งไป endpoint อื่นก็ผิดเหมือนกัน) |
| **402** | Payment Required -- เครดิตหมด/ยังไม่จ่ายเงิน | NO | หยุดทันที ส่ง error กลับ client (ไม่ retry เพราะเป็นปัญหา billing) |
| **403** | Forbidden -- ไม่มีสิทธิ์เข้าถึง model/resource นี้ | NO | หยุดทันที ส่ง error กลับ client |
| **404** | Not Found -- path หรือ model ไม่มีอยู่ | NO | หยุดทันที ส่ง error กลับ client |
| **413** | Payload Too Large -- request body ใหญ่เกินไป | NO | หยุดทันที ส่ง error กลับ client (ส่งไป endpoint อื่นก็เกินเหมือนกัน) |
| **429** | Too Many Requests -- **วิเคราะห์เพิ่ม** (ดูด้านล่าง) | DEPENDS | ขึ้นอยู่กับ sub-classification |
| **503** | Service Unavailable -- server ล่มชั่วคราว | YES | record failure ใน circuit breaker แล้วลอง endpoint ถัดไป |
| **504** | Gateway Timeout -- upstream timeout | YES | record failure ใน circuit breaker แล้วลอง endpoint ถัดไป |
| **5xx อื่นๆ** | Server Error ทั่วไป | YES | record failure ใน circuit breaker แล้วลอง endpoint ถัดไป |
| **4xx อื่นๆ** | Client Error ที่ไม่ใช่ข้างบน | NO | หยุดทันที ส่ง error กลับ client |

### 429 Sub-classification (วิเคราะห์ 429 อย่างละเอียด)

429 ไม่ได้แปลว่า "rate limit" เหมือนกันหมด -- relay อ่าน response body แล้ววิเคราะห์เพิ่มเติม:

| 429 Type | ตรวจจาก body | Retry? | Action |
|----------|-------------|--------|--------|
| **Spend Cap** | body มีคำว่า `spend`, `limit_usd`, หรือ `cap` | NO | หยุดทันที -- เงินหมดส่งไป endpoint อื่นก็เงินหมดเหมือนกัน (ถ้าเป็น API key เดียวกัน) |
| **Concurrent Limit** | body มีคำว่า `concurrent` | YES (same endpoint) | รอ 1 วินาที แล้วลอง endpoint **เดิม**อีกครั้ง (เพราะ concurrent limit หมายถึงมี request ค้างอยู่ รอแป๊บเดียวก็ว่างแล้ว) |
| **Rate Limit ทั่วไป** | ไม่ match ทั้งสองข้างบน | YES (next endpoint) | record failure แล้วลอง endpoint **ถัดไป** (endpoint อื่นอาจยังไม่โดน rate limit) |

---

## Failover Algorithm

request ทุกตัวจะผ่าน flow นี้:

```
Client ส่ง request มา (model: "opus")
         │
         ▼
    ┌─────────────┐
    │ Resolve      │  ← ตรวจ alias: "opus" → "claude-opus-4-7"
    │ Alias        │
    └──────┬──────┘
           │
           ▼
    ┌─────────────┐
    │ Resolve      │  ← หา model group → ได้ candidates:
    │ Model Group  │     [native(w:100), aws(w:90), mirror(w:70)]
    └──────┬──────┘     (เรียงตาม weight จากมากไปน้อย)
           │
           ▼
    ┌─────────────┐
    │ Filter       │  ← ตัด endpoint ที่ circuit open ออก
    │ Available    │     เช่น aws พัง → เหลือ [native, mirror]
    └──────┬──────┘
           │
           ▼
    ┌─────────────┐     ถ้า candidates ว่าง + มี fallback_to
    │ Fallback?    │──── ลอง model group อื่น (สูงสุด 5 ชั้น)
    └──────┬──────┘
           │ มี candidates
           ▼
    ┌──────────────────────────────────────────────┐
    │             Failover Loop                     │
    │                                               │
    │  attempt = 0                                  │
    │  for each candidate:                          │
    │    ├─ ถ้า attempt >= max_retries → หยุด       │
    │    ├─ ถ้า circuit open → skip (ไม่นับ attempt) │
    │    ├─ attempt++                                │
    │    ├─ แปลง model name (ใส่ prefix ถ้ามี)       │
    │    ├─ forward request ไป endpoint              │
    │    │                                           │
    │    ├─ response < 400?                          │
    │    │   YES → success ✓ ส่ง response กลับ client │
    │    │                                           │
    │    ├─ 401/402/403/404/413?                     │
    │    │   YES → หยุดทันที ส่ง error กลับ client    │
    │    │                                           │
    │    ├─ 429 spend cap?                           │
    │    │   YES → หยุดทันที                          │
    │    │                                           │
    │    ├─ 429 concurrent?                          │
    │    │   YES → รอ 1s แล้วลอง endpoint เดิมอีกครั้ง│
    │    │                                           │
    │    ├─ 429 rate limit / 503 / 504 / 5xx?        │
    │    │   YES → record failure แล้วลอง endpoint   │
    │    │         ถัดไป (หลัง retry_delay)           │
    │    │                                           │
    │    └─ sleep(retry_delay) ก่อนลอง endpoint ถัดไป│
    │                                               │
    │  ถ้าลองครบ max_retries แล้วยังไม่สำเร็จ:       │
    │  → ตอบ 502 Bad Gateway กลับ client             │
    └──────────────────────────────────────────────┘
```

---

## External Providers

relay รองรับ provider ที่ใช้ OpenAI-compatible API ได้ด้วยการตั้งค่า `format: "openai"`:

### DeepSeek

```yaml
endpoints:
  deepseek:
    base_url: "https://api.deepseek.com"
    api_key: "${DEEPSEEK_API_KEY}"
    format: "openai"
    weight: 60

models:
  deepseek-chat: [deepseek]
  deepseek-reasoner: [deepseek]
```

### OpenRouter

```yaml
endpoints:
  openrouter:
    base_url: "https://openrouter.ai/api"
    api_key: "${OPENROUTER_API_KEY}"
    format: "openai"
    weight: 50

models:
  openrouter-claude: [openrouter]
```

### Anthropic Direct

```yaml
endpoints:
  anthropic-direct:
    base_url: "https://api.anthropic.com"
    api_key: "${ANTHROPIC_API_KEY}"
    format: "anthropic"
    weight: 80

models:
  claude-opus-4-7: [anthropic-direct]
```

### ผสม providers หลายตัว

ใช้หลาย provider ร่วมกันได้ -- relay จะ failover ข้าม provider อัตโนมัติ:

```yaml
endpoints:
  maxplus:
    base_url: "https://api.maxplus-ai.cc"
    weight: 100
  anthropic-direct:
    base_url: "https://api.anthropic.com"
    api_key: "${ANTHROPIC_API_KEY}"
    weight: 80
  openrouter:
    base_url: "https://openrouter.ai/api"
    api_key: "${OPENROUTER_API_KEY}"
    format: "openai"
    weight: 50

models:
  claude-opus-4-7: [maxplus, anthropic-direct, openrouter]
```

ใน setup นี้ request จะถูกส่งไป maxplus ก่อน (weight 100) ถ้าพังจะลอง anthropic-direct (weight 80) ถ้าพังอีกจะลอง openrouter (weight 50) -- ข้าม provider แบบ seamless

---

## Web Dashboard

เข้าถึง dashboard ผ่าน browser ที่ `http://127.0.0.1:8080/ui`

### Dashboard แสดงอะไรบ้าง?

- **Live Logs** -- เห็น request/response แบบ real-time ผ่าน Server-Sent Events (SSE) -- ไม่ต้อง refresh หน้า เห็น event ทุกตัวทันทีที่เกิดขึ้น
- **Endpoint Health** -- สถานะของแต่ละ endpoint: HEALTHY / DEGRADED / DOWN, latency, circuit breaker state (closed/open/half-open), เวลา last check
- **Metrics** -- total requests, success count, failure count, average latency, uptime

### API Endpoints ของ Dashboard

| Path | Method | คำอธิบาย |
|------|--------|----------|
| `/ui` | GET | หน้า dashboard HTML |
| `/ui/events` | GET | SSE stream ของ events ทั้งหมด (request, success, failure, fallback, skip, health change) |
| `/ui/stats` | GET | JSON metrics: total_requests, total_success, total_failures, avg_latency_ms, uptime_seconds |
| `/ui/health` | GET | JSON array ของ endpoint health: id, status, latency_ms, circuit state, last_check |

สามารถ integrate กับ monitoring tool อื่นได้โดย poll `/ui/stats` และ `/ui/health` เป็น JSON API

---

## Hot Reload

relay มี file watcher ที่ตรวจ `config.yaml` ทุก 5 วินาที

### ทำงานยังไง?

1. Watcher ตรวจ modification time ของ config file ทุก 5 วินาที
2. ถ้า modification time เปลี่ยน (ไฟล์ถูกแก้) → load config ใหม่
3. Validate config ใหม่ -- ถ้า validation ไม่ผ่าน จะ log error แล้วเก็บ config เก่าไว้ใช้ต่อ (safe rollback)
4. ถ้า validation ผ่าน → สร้าง endpoint pool ใหม่ + router ใหม่
5. ทำ **atomic swap**: เปลี่ยน pointer จาก state เก่าไปใช้ state ใหม่ (`atomic.Pointer`) -- request ที่กำลังทำอยู่จะใช้ state เก่าจนเสร็จ request ใหม่จะใช้ state ใหม่ทันที
6. Update health checker และ dashboard ให้ใช้ pool ใหม่
7. Log จำนวน endpoints, model groups, aliases ที่ reload ได้

### สิ่งที่ reload ได้

- Endpoints (เพิ่ม/ลบ/แก้ไข)
- Models / Model Groups
- Aliases
- Failover settings

### สิ่งที่ต้อง restart

- `server.listen` (เปลี่ยนพอร์ตต้อง restart)
- Server timeouts

### ตัวอย่าง

```bash
# แก้ config.yaml (เช่น เพิ่ม endpoint ใหม่)
vim config.yaml

# ไม่ต้องทำอะไรเลย -- relay จะ detect การเปลี่ยนแปลงภายใน 5 วินาที
# ดู log จะเห็น:
#   INFO config changed, reloading...
#   INFO reload OK: 4 endpoints, 8 groups, 3 aliases
```

---

## แก้ปัญหา (Troubleshooting)

### MaxPlus install script ทับ settings.json

ปัญหาที่พบบ่อย: MaxPlus install script ตั้ง environment variable `ANTHROPIC_BASE_URL` ไว้ใน shell RC file หรือ Windows Registry ซึ่งจะ override ค่าที่ตั้งใน settings.json

**วิธีตรวจ:**

บน macOS/Linux -- ตรวจไฟล์ RC:

```bash
grep ANTHROPIC_BASE_URL ~/.bashrc ~/.zshrc ~/.profile 2>/dev/null
```

บน Windows -- ตรวจ environment variable:

```powershell
# ตรวจ user environment variable
[System.Environment]::GetEnvironmentVariable("ANTHROPIC_BASE_URL", "User")

# ตรวจ system environment variable
[System.Environment]::GetEnvironmentVariable("ANTHROPIC_BASE_URL", "Machine")
```

**วิธีแก้:**

- ลบบรรทัด `export ANTHROPIC_BASE_URL=...` ออกจาก shell RC file
- หรือบน Windows ลบ environment variable ออกจาก System Properties > Environment Variables
- แล้วตั้งค่าใน settings.json ของ app แทน (ดูหัวข้อ "ตั้งค่า settings.json" ด้านบน)

### เปิด/ปิด relay ชั่วคราว

ถ้าต้องการ bypass relay ชั่วคราว (เช่น debug) ให้เปลี่ยน `ANTHROPIC_BASE_URL`:

```json
// ใช้ relay
{
  "env": {
    "ANTHROPIC_BASE_URL": "http://127.0.0.1:8080"
  }
}

// bypass relay (ส่งตรงไป API)
{
  "env": {
    "ANTHROPIC_BASE_URL": "https://api.anthropic.com"
  }
}
```

หรือลบ `ANTHROPIC_BASE_URL` ออก -- app จะใช้ default URL ของ provider

### Reset ค่า default ทั้งหมด

```bash
# copy config ใหม่จาก example
cp config.example.yaml config.yaml
# relay จะ reload อัตโนมัติ
```

### Circuit breaker ติดค้าง open

ถ้า endpoint กลับมาปกติแล้วแต่ circuit ยังไม่เปิด:

1. **รอ timeout** -- circuit จะเปลี่ยนเป็น half-open หลัง `circuit_breaker.timeout` (default: 30s) แล้วทดสอบ request ใหม่
2. **เปิด health check** -- ใส่ `health_check.enabled: true` ใน config แล้ว health checker จะ reset circuit ให้เมื่อ endpoint กลับมา healthy
3. **Restart relay** -- circuit state อยู่ใน memory ไม่ได้ persist ดังนั้น restart relay จะ reset circuit ทั้งหมด

### Endpoint ไม่มีตัวไหน available เลย

ถ้าเห็น error `all endpoints unavailable for model "xxx"`:

1. ตรวจว่า endpoint URL ถูกต้อง
2. ตรวจว่า API key ถูกต้อง (ถ้าใช้ `${ENV_VAR}` ตรวจว่า env var ถูก set)
3. ดู dashboard ที่ `/ui/health` ว่า endpoint status เป็นอะไร
4. ตรวจ circuit breaker state -- ถ้า circuit เปิดหมดทุกตัว อาจต้องรอ timeout หรือ restart relay
5. ลอง reduce `failure_threshold` (เช่น เปลี่ยนจาก 3 เป็น 5) ถ้า endpoint พังบ่อยชั่วคราว

### Request body ใหญ่เกิน

relay จำกัด request body ที่ 10 MB (`maxRequestBody = 10 << 20`) -- ถ้า request ใหญ่กว่านี้จะได้ 400 Bad Request

### Log ไม่แสดง

ตรวจ logging config:

```yaml
logging:
  level: "debug"           # เปลี่ยนจาก "info" เป็น "debug" เพื่อเห็น log เพิ่ม
  format: "pretty"         # "pretty" = สี ANSI, "json" = structured log
  show_headers: true       # แสดง request headers ใน log
  show_body_preview: 200   # แสดง body preview กี่ bytes (0 = ไม่แสดง)
```

---

## Architecture

```
┌───────────────────────────────────────────────────────────────────┐
│                        MaxPlus Relay                              │
│                                                                   │
│  ┌──────────┐   ┌──────────┐   ┌──────────┐   ┌──────────────┐  │
│  │ Recovery │──▶│RequestID │──▶│ Metrics  │──▶│ Proxy Handler│  │
│  │Middleware│   │Middleware│   │Middleware│   │              │  │
│  └──────────┘   └──────────┘   └──────────┘   │  ┌────────┐ │  │
│                                                │  │ Router │ │  │
│                                                │  └────┬───┘ │  │
│                                                │       │     │  │
│                                                │  ┌────▼───┐ │  │
│                                                │  │Failover│ │  │
│                                                │  │ Loop   │ │  │
│                                                │  └────┬───┘ │  │
│                                                │       │     │  │
│  ┌──────────────────────────────────────────┐  │  ┌────▼───┐ │  │
│  │           Endpoint Pool                  │◀─│──│Forward │ │  │
│  │                                          │  │  └────────┘ │  │
│  │  ┌────────┐ ┌────────┐ ┌────────┐       │  └──────────────┘  │
│  │  │native  │ │  aws   │ │mirror  │ ...   │                    │
│  │  │w:100   │ │ w:90   │ │ w:70   │       │         │          │
│  │  │breaker │ │breaker │ │breaker │       │         │          │
│  │  └────────┘ └────────┘ └────────┘       │         │ events   │
│  └──────────────────────────────────────────┘         │          │
│                    ▲                                  ▼          │
│                    │                          ┌──────────────┐   │
│  ┌──────────────┐  │                          │  Event Bus   │   │
│  │   Health     │──┘                          │  (ring: 1000)│   │
│  │   Checker    │                             └──────┬───────┘   │
│  │  (30s poll)  │                                    │           │
│  └──────────────┘                             ┌──────▼───────┐   │
│                                               │  Web UI      │   │
│  ┌──────────────┐                             │  /ui         │   │
│  │   Config     │                             │  /ui/events  │   │
│  │   Watcher    │                             │  /ui/stats   │   │
│  │  (5s poll)   │──── reload ────▶ all        │  /ui/health  │   │
│  └──────────────┘                             └──────────────┘   │
│                                                                   │
└───────────────────────────────────────────────────────────────────┘
           │                          │                    │
           ▼                          ▼                    ▼
    ┌──────────────┐          ┌──────────────┐     ┌──────────────┐
    │ Endpoint A   │          │ Endpoint B   │     │ Endpoint C   │
    │ (upstream)   │          │ (upstream)   │     │ (upstream)   │
    └──────────────┘          └──────────────┘     └──────────────┘
```

### Internal Components

| Component | Package | หน้าที่ |
|-----------|---------|---------|
| **Config Loader** | `internal/config` | load + validate YAML config, expand env vars, auto-convert `models` shorthand เป็น `model_groups` |
| **Endpoint Pool** | `internal/endpoint` | เก็บ endpoint ทั้งหมด เรียงตาม weight, track status + latency |
| **Circuit Breaker** | `internal/circuit` | state machine (closed/open/half-open) ป้องกัน request ไป endpoint ที่พัง |
| **Router** | `internal/router` | resolve model name (alias -> model group -> candidates), sort by weight, handle fallback chain |
| **Proxy Handler** | `internal/proxy` | อ่าน request body, จำแนก API format (Anthropic/OpenAI), รัน failover loop, forward ไป upstream, pipe response กลับ |
| **Streaming** | `internal/proxy` | flush SSE chunks ทีละก้อน สำหรับ streaming response |
| **Event Bus** | `internal/events` | ring buffer (1000 events) + pub/sub สำหรับ dashboard SSE |
| **Web UI** | `internal/webui` | serve dashboard HTML, SSE event stream, stats + health JSON API |
| **Health Checker** | `internal/health` | background goroutine poll OPTIONS ไป endpoint ทุก 30s, update status + circuit |
| **Config Watcher** | `internal/reload` | poll file modification time ทุก 5s, reload + atomic swap |
| **Middleware** | `internal/middleware` | Recovery (panic catch), Request ID, Metrics (count + latency) |
| **Logger** | `internal/logging` | colored terminal output, health table, banner |

---

## Docs Site

เอกสารเพิ่มเติมดูได้ที่ GitHub Pages:

[https://botnick.github.io/maxplus-relay](https://botnick.github.io/maxplus-relay)

---

## License

MIT License -- ใช้ได้อิสระทั้ง commercial และ open source

ดูรายละเอียดที่ [LICENSE](LICENSE)
