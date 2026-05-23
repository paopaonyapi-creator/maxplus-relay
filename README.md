# MaxPlus Relay — AI API Failover Proxy

Open-source Go proxy ที่ failover อัตโนมัติระหว่าง AI API endpoints — รองรับ Claude Code, opencode, Hermes Agent, OpenClaw, Codex CLI และอื่นๆ ที่ใช้ Anthropic/OpenAI API

```
Your App  →  MaxPlus Relay  →  Endpoint A (ถ้าพัง →)  Endpoint B  →  Endpoint C
                                  ↑ auto-failover · circuit breaker · zero downtime
```

[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![License](https://img.shields.io/badge/License-MIT-green)](LICENSE)
[![Release](https://img.shields.io/github/v/release/botnick/maxplus-relay)](https://github.com/botnick/maxplus-relay/releases)

## ทำไมต้องใช้?

ถ้าคุณใช้ **Claude Code** หรือ AI coding tools อื่นๆ กับ [MaxPlus AI](https://maxplus-ai.cc/invite/J869MRGH) หรือ provider อื่น — **MaxPlus Relay** ช่วยให้:

- ไม่ต้องกลัว endpoint ล่ม — **failover อัตโนมัติ** ลอง endpoint ถัดไปทันที
- ไม่ต้อง restart เมื่อเปลี่ยน config — **hot reload** ภายใน 5 วินาที
- ดู status แบบ real-time — **web dashboard** ที่ `http://127.0.0.1:8080/ui`
- รองรับหลาย provider พร้อมกัน — MaxPlus, DeepSeek, OpenRouter ใน config เดียว

## Features

| Feature | รายละเอียด |
|---------|-----------|
| Auto Failover | endpoint พัง ลองอันถัดไปตาม weight |
| Circuit Breaker | endpoint พังซ้ำ หยุดส่งชั่วคราว |
| Smart 429 | วิเคราะห์ spend cap / concurrent / rate limit อัตโนมัติ |
| Hot Reload | แก้ config แล้วใช้ได้เลย ไม่ต้อง restart |
| Web Dashboard | live logs, metrics, health ผ่าน browser |
| Dual Protocol | Anthropic API + OpenAI API format |
| Multi-Provider | เพิ่ม provider ได้ไม่จำกัดใน config |
| Single Binary | build แล้วรันได้เลย ไม่มี dependency |

## Quick Start

```bash
# Clone & build
git clone https://github.com/botnick/maxplus-relay.git
cd maxplus-relay
go build -o maxplus-relay ./cmd/maxplus-relay

# สร้าง config แล้วรัน
cp config.example.yaml config.yaml
./maxplus-relay
```

หรือ download binary จาก [Releases](https://github.com/botnick/maxplus-relay/releases) — มี Linux, macOS, Windows

## ตั้งค่าแอป

ชี้ `ANTHROPIC_BASE_URL` มาที่ relay แค่นี้:

```json
{
  "env": {
    "ANTHROPIC_BASE_URL": "http://127.0.0.1:8080",
    "ANTHROPIC_API_KEY": "your-api-key"
  }
}
```

> **ยังไม่มี API Key?** สมัคร [MaxPlus AI](https://maxplus-ai.cc/invite/J869MRGH) เพื่อใช้ Claude, GPT ผ่าน API ได้เลย

ใช้ได้กับ **Claude Code** · **opencode** · **Hermes Agent** · **OpenClaw** · **Codex CLI**

## Config ตัวอย่าง

```yaml
server:
  listen: "127.0.0.1:8080"

endpoints:
  main:
    base_url: "https://api.maxplus-ai.cc"
    weight: 100
  backup:
    base_url: "https://api.maxplus-ai.cc/mirrorpools"
    weight: 70

models:
  claude-opus-4-7: [main, backup]
  claude-sonnet-4-6: [main, backup]

aliases:
  opus: claude-opus-4-7
```

ดูตัวอย่างเต็มที่ [`config.example.yaml`](config.example.yaml)

## Error Handling

| Error | Action |
|-------|--------|
| 401 key ผิด | หยุดทันที |
| 402 เครดิตหมด | หยุดทันที |
| 429 spend cap | หยุดทันที |
| 429 concurrent | รอแล้วลอง endpoint เดิม |
| 429 rate limit | ลอง endpoint ถัดไป |
| 503/504 | ลอง endpoint ถัดไป |

## เอกสาร & เครื่องมือ

- 📖 [เอกสารครบ + แก้ปัญหา](https://botnick.github.io/maxplus-relay/) — ติดตั้ง, config, troubleshooting
- 🔧 [Config Builder](https://botnick.github.io/maxplus-relay/config.html) — สร้าง config.yaml แบบ visual
- 📦 [Downloads](https://github.com/botnick/maxplus-relay/releases) — binary สำหรับ Linux, macOS, Windows

## License

MIT
