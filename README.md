# 🛠️ Home Router DDNS (IPv6)

> Get public IPv6 address via SSH from your router and dynamically update DNS providers

<p align="center">
  <img src="https://img.shields.io/badge/Built%20with-OpenCode-2R1813?style=flat-square&logo=lightbulb" alt="Built with OpenCode">
  <img src="https://img.shields.io/badge/AI%20Model-Minimax%20M2.7-FF6B35?style=flat-square&logo=robot" alt="Minimax M2.7">
  <img src="https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go Version">
  <img src="https://img.shields.io/badge/DNS-Cloudflare%20%7C%20DNSPod-FF9900?style=flat-square" alt="DNS Providers">
</p>

---

<div align="center">

**[🌐 English](./README.md)** | **[📖 中文](./README_ZH.md)**

</div>

---

## ✨ Features

- 🔓 **Auto-fetch IPv6** - Connect to router via SSH and get public IPv6 in real-time
- ☁️ **Multi-DNS Support** - Cloudflare and Tencent DNSPod
- 🔄 **Smart Update** - Automatically update DNS records when IPv6 changes
- 🐳 **Docker Ready** - One-click deploy to NAS or any Docker environment
- 🔒 **Secure Auth** - SSH key authentication supported, no plain password storage

## 🚀 Quick Start

### Prerequisites

- Go 1.21+
- SSH client
- IPv6-enabled router

### Clone

```bash
git clone https://github.com/reY2ox/home-router-ddns-ipv6.git
cd home-router-ddns-ipv6
```

### Configure

```bash
cp configs/.env.example configs/.env
vim configs/.env
```

### Run

```bash
go mod tidy
go run ./cmd
```

## 🐳 Docker Deployment

```bash
# Build and start
docker-compose up -d

# View logs
docker-compose logs -f
```

## ⚙️ Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `CHECK_INTERVAL` | Check interval | `5m` |
| `DNS_PROVIDER` | DNS provider | `cloudflare` |
| `ROUTER_HOST` | Router IP | - |

For full configuration, see [Chinese Docs](./README_ZH.md#配置说明)

## 🏗️ Project Structure

```
ddns/
├── cmd/
│   └── main.go              # Entry point
├── internal/
│   ├── config/              # Config loading
│   ├── dns/                 # DNS provider implementations
│   │   ├── provider.go      # Provider interface
│   │   ├── tencent.go       # Tencent DNSPod
│   │   └── cloudflare.go    # Cloudflare
│   ├── logger/              # Logging
│   └── ssh/                 # SSH client
├── configs/
│   └── .env.example         # Config template
├── Dockerfile               # Docker image
├── docker-compose.yaml      # Docker Compose
└── go.mod                   # Go modules
```

## 🛡️ Security Tips

- Use SSH key authentication in production
- Don't commit `configs/.env` to version control
- Keep dependencies updated

---

<div align="center">

**Built with 💻 by [OpenCode](https://opencode.ai) + 🤖 Minimax M2.7**

*This project was created using OpenCode, an AI-powered coding assistant, with the Minimax M2.7 model.*

</div>
