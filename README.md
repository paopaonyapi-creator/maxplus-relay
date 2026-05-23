# MaxPlus Relay

**AI API Relay** — Proxy ตัวกลางที่นั่งระหว่าง app กับ AI endpoints, failover อัตโนมัติ, zero downtime.

An intelligent relay proxy that sits between your AI apps and API endpoints. Auto-failover, circuit breaking, real-time dashboard.

---

## ทำอะไรได้?

```
Your App  →  MaxPlus Relay  →  Endpoint A (ถ้าพัง →)  Endpoint B  →  Endpoint C
                                  ↑ auto-failover, ไม่ต้องแก้ code
```

- **Failover อัตโนมัติ** — endpoint พัง → ลองอันถัดไปทันที
- **Circuit Breaker** — endpoint พังซ้ำ → หยุดส่ง → ลองใหม่ทีหลัง
- **Smart Error Handling** — 401/402 ไม่ retry (key ผิด), 503/504 retry (server พัง)
- **Hot Reload** — แก้ config แล้ว reload อัตโนมัติ ไม่ต้อง restart
- **Web Dashboard** — ดู logs, metrics, endpoint health แบบ real-time
- **Multi-provider** — MaxPlus AI, DeepSeek, OpenRouter, Anthropic, OpenAI
- **Dual Protocol** — Anthropic API + OpenAI API format

---

## Quick Start

### 1. ดาวน์โหลด

```bash
# Build from source
git clone https://github.com/user/maxplus-relay.git
cd maxplus-relay
go build -o maxplus-relay ./cmd/maxplus-relay
```

### 2. ตั้งค่า

```bash
cp config.example.yaml config.yaml
# แก้ไข config.yaml ตามต้องการ
```

### 3. รัน

```bash
./maxplus-relay -config config.yaml
```

### 4. ใช้งาน

ชี้ `ANTHROPIC_BASE_URL` มาที่ relay:

```json
{
  "env": {
    "ANTHROPIC_BASE_URL": "http://127.0.0.1:8080",
    "ANTHROPIC_API_KEY": "your-api-key"
  }
}
```

ใช้ได้กับ **Claude Code**, **opencode**, **Hermes Agent**, **OpenClaw** — ไม่ต้องแก้ code เลย.

---

## Config

```yaml
# กำหนด endpoints (weight สูง = ลองก่อน)
endpoints:
  main:
    base_url: "https://api.maxplus-ai.cc"
    weight: 100
  backup:
    base_url: "https://api.maxplus-ai.cc/mirrorpools"
    weight: 70

# จับคู่ model กับ endpoints
models:
  claude-opus-4-7: [main, backup]
  claude-sonnet-4-6: [main, backup]

# ชื่อย่อ
aliases:
  opus: claude-opus-4-7
```

ดูตัวอย่างเต็มที่ [`config.example.yaml`](config.example.yaml)

---

## Dashboard

เปิด `http://127.0.0.1:8080/ui` ดู:

- **Live Logs** — request/response แบบ streaming
- **Endpoint Health** — สถานะ, latency, circuit state
- **Metrics** — total requests, success rate, avg latency

---

## Error Handling

| Error | ทำอะไร |
|-------|--------|
| 401 key ผิด | หยุดทันที ไม่ retry |
| 402 เครดิตหมด | หยุดทันที |
| 429 rate limit | วิเคราะห์: spend cap → หยุด, concurrent → รอแล้วลองใหม่ |
| 503 server down | ลอง endpoint ถัดไป |
| 504 timeout | ลอง endpoint ถัดไป |

---

## External Providers

เพิ่ม DeepSeek, OpenRouter, หรือ provider อื่น:

```yaml
endpoints:
  deepseek:
    base_url: "https://api.deepseek.com"
    api_key: "${DEEPSEEK_API_KEY}"
    format: "openai"
    weight: 60

models:
  deepseek-chat: [deepseek]
```

---

## Architecture

```
┌─────────────┐     ┌──────────────┐     ┌─────────────┐
│  Claude Code │────▶│ MaxPlus Relay│────▶│  Endpoint A │
│  opencode    │     │              │──╳──│  Endpoint B │ (down)
│  Hermes      │     │  failover ─▶ │────▶│  Endpoint C │
│  OpenClaw    │     │  dashboard   │     └─────────────┘
└─────────────┘     └──────────────┘
```

---

## License

MIT
