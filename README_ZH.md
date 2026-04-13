# 🛠️ Home Router DDNS (IPv6)

> 通过 SSH 登录路由器获取公网 IPv6 地址，动态更新到 DNS 服务商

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

## ✨ 功能特性

- 🔓 **自动获取 IPv6** - 通过 SSH 连接路由器，实时获取公网 IPv6 地址
- ☁️ **多 DNS 支持** - 支持 Cloudflare 和腾讯云 DNSPod
- 🔄 **智能更新** - 检测到 IPv6 变化时自动更新 DNS 记录
- 🐳 **Docker 部署** - 一键部署到 NAS 或任何 Docker 环境
- 🔒 **安全认证** - 支持 SSH 密钥认证，避免密码明文存储

## 🚀 快速开始

### 前置要求

- Go 1.21+
- SSH 客户端
- 支持 IPv6 的路由器

### 克隆项目

```bash
git clone https://github.com/reY2ox/home-router-ddns-ipv6.git
cd home-router-ddns-ipv6
```

### 配置

```bash
cp configs/.env.example configs/.env
vim configs/.env
```

### 运行

```bash
go mod tidy
go run ./cmd
```

## 🐳 Docker 部署

```bash
# 构建并启动
docker-compose up -d

# 查看日志
docker-compose logs -f
```

## ⚙️ 配置说明

### 1. 复制配置模板

```bash
cp configs/.env.example configs/.env
```

### 2. 编辑配置文件

```bash
vi configs/.env
```

#### 通用配置

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `APP_ENV` | 环境 | `prod` |
| `LOG_LEVEL` | 日志级别 | `info` |
| `CHECK_INTERVAL` | 检查间隔 | `5m` |
| `NETWORK_INTERFACE` | 网卡名称 | `ppp0` |
| `DNS_PROVIDER` | DNS 提供商 | `cloudflare` |

#### 路由器配置（SSH 登录）

| 变量 | 说明 | 示例 |
|------|------|------|
| `ROUTER_HOST` | 路由器 IP | `192.168.1.1` |
| `ROUTER_PORT` | SSH 端口 | `22` |
| `ROUTER_USERNAME` | 用户名 | `admin` |
| `ROUTER_PASSWORD` | 密码 | `your_password` |
| `ROUTER_KEY_PATH` | SSH 密钥路径 | `~/.ssh/id_rsa` |

> **注意**：密码和密钥二选一，优先使用密钥认证。

#### 腾讯云 DNSPod 配置

| 变量 | 说明 | 获取方式 |
|------|------|----------|
| `TENCENT_SECRETID` | SecretId | [DNSPod 控制台](https://console.dnspod.cn) → API 密钥 |
| `TENCENT_SECRETKEY` | SecretKey | 同上 |
| `TENCENT_DOMAIN` | 主域名 | 如 `example.com` |
| `TENCENT_SUBDOMAIN` | 子域名 | 如 `ddns`（最终记录为 `ddns.example.com`） |
| `TENCENT_REGION` | 区域 | `ap-guangzhou` |

#### Cloudflare 配置

| 变量 | 说明 | 获取方式 |
|------|------|----------|
| `CLOUDFLARE_API_TOKEN` | API Token | Cloudflare 面板 → My Profile → API Tokens |
| `CLOUDFLARE_ZONE_ID` | Zone ID | 域名 Overview 页面右侧 |
| `CLOUDFLARE_RECORD_NAME` | 完整记录名 | 如 `ddns.example.com` |

### 3. 完整配置示例

#### 使用腾讯云 DNSPod

```env
LOG_LEVEL=info
CHECK_INTERVAL=5m

ROUTER_HOST=192.168.1.1
ROUTER_PORT=22
ROUTER_USERNAME=admin
ROUTER_PASSWORD=your_password
NETWORK_INTERFACE=ppp0

DNS_PROVIDER=tencent
TENCENT_SECRETID=1234567890
TENCENT_SECRETKEY=abcdef123456
TENCENT_DOMAIN=example.com
TENCENT_SUBDOMAIN=ddns
TENCENT_REGION=ap-guangzhou
```

#### 使用 Cloudflare

```env
LOG_LEVEL=info
CHECK_INTERVAL=5m

ROUTER_HOST=192.168.1.1
ROUTER_PORT=22
ROUTER_USERNAME=admin
ROUTER_PASSWORD=your_password
NETWORK_INTERFACE=ppp0

DNS_PROVIDER=cloudflare
CLOUDFLARE_API_TOKEN=abcdef1234567890
CLOUDFLARE_ZONE_ID=abc123def456
CLOUDFLARE_RECORD_NAME=ddns.example.com
```

---

## 运行方式

### 方式一：本地运行（开发测试）

#### 前置条件

- Go 1.21+
- SSH 客户端

#### 步骤

```bash
# 1. 进入项目目录
cd ddns

# 2. 下载依赖
go mod tidy

# 3. 运行
go run ./cmd
```

#### 输出示例

```
2026/03/30 15:00:00 DDNS service starting...
2026/03/30 15:00:01 Connected to router 192.168.1.1
2026/03/30 15:00:01 Using DNS provider: cloudflare
2026/03/30 15:00:02 Current IPv6: 240e:1234:5678:abcd::1
2026/03/30 15:00:02 Updated DNS record ddns.example.com -> 240e:1234:5678:abcd::1
```

### 方式二：Docker 运行（NAS 推荐）

#### 前置条件

- Docker
- Docker Compose
- Mac 交叉编译后上传（国内网络 Go 模块下载慢）

#### 步骤

**Mac 上打包依赖：**

```bash
# 1. 创建 vendor 目录（包含所有依赖）
go mod vendor

# 2. 打包（排除 .git 等不必要文件）
tar --exclude='.git' --exclude='vendor.tar.gz' -czvf vendor.tar.gz .

# 3. 拷贝到 NAS
scp vendor.tar.gz user@nas:/path/to/ddns/
```

**NAS 上构建运行：**

```bash
# 1. 解压
tar -xzvf vendor.tar.gz

# 2. 构建（使用本地 vendor，不依赖 Go 模块代理）
docker-compose -f docker-compose.yaml build --no-cache

# 3. 启动
docker-compose -f docker-compose.yaml up -d
```

**其他 Docker 命令：**

```bash
# 临时运行（前台）
docker-compose -f docker-compose.yaml up

# 查看日志
docker-compose -f docker-compose.yaml logs -f

# 停止服务
docker-compose -f docker-compose.yaml down

# 重新构建
docker-compose -f docker-compose.yaml build --no-cache && docker-compose -f docker-compose.yaml up -d
```

---

## 功能验证

### 验证 SSH 连接

```bash
ssh -p 22 admin@192.168.1.1 "ip -6 addr show ppp0"
```

成功时输出包含 `inet6` 地址：

```
pnp0: <POINTOPOINT,MULTICAST,NOARP,UP,LOWER_UP> mtu 1500 qdisc fwd
    link/ppp
    inet6 240e:1234:5678:abcd::1/64 scope global dynamic
```

### 验证腾讯云 DNSPod API

```bash
curl -X POST https://dnsapi.cn/Record.List \
  -d "login_token=你的SecretId,你的SecretKey&domain=你的域名"
```

### 验证 Cloudflare API

```bash
curl -X GET "https://api.cloudflare.com/client/v4/zones/你的ZoneID/dns_records" \
  -H "Authorization: Bearer 你的APIToken" \
  -H "Content-Type: application/json"
```

---

## 常见问题

### 1. SSH 连接失败

- 检查路由器 IP、端口、用户名、密码是否正确
- 确认路由器已开启 SSH 服务
- 检查防火墙是否放行 SSH 端口

### 2. 无法获取 IPv6 地址

- 确认路由器上 `ppp0` 接口存在
- 确认该接口已分配 IPv6 地址
- 可尝试手动执行 `ip -6 addr show ppp0` 检查

### 3. DNS 更新失败

- 腾讯云：确认 SecretId/SecretKey 有效，且已开通 DNSPod 服务
- Cloudflare：确认 API Token 有 DNS 读写权限，Zone ID 正确
- 确认子域名已存在（首次运行会自动创建）

### 4. Docker 配置文件挂载

所有配置通过 `configs/.env` 文件管理，无需在 `docker-compose.yaml` 中重复配置敏感信息。

如需挂载 SSH 密钥（使用密钥认证时）：

```yaml
volumes:
  - ~/.ssh:/root/.ssh:ro
```

并在 `configs/.env` 中设置：

```
ROUTER_KEY_PATH=/root/.ssh/id_rsa
```

---

## 🏗️ 项目结构

```
ddns/
├── cmd/
│   └── main.go              # 程序入口
├── internal/
│   ├── config/              # 配置加载
│   ├── dns/                 # DNS 服务商实现
│   │   ├── provider.go      # Provider 接口定义
│   │   ├── tencent.go       # 腾讯云 DNSPod
│   │   └── cloudflare.go    # Cloudflare
│   ├── logger/              # 日志模块
│   └── ssh/                 # SSH 客户端
├── configs/
│   └── .env.example         # 配置示例
├── Dockerfile               # Docker 镜像构建
├── docker-compose.yaml      # Docker Compose 编排
└── go.mod                   # Go 模块依赖
```

## 🛡️ 注意事项

1. **安全建议**：生产环境建议使用 SSH 密钥认证，避免密码明文存储
2. **IPv6 兼容性**：本项目仅支持 IPv6（AAAA 记录），不支持 IPv4
3. **检查间隔**：建议设置为 5-10 分钟，过于频繁可能触发 DNS 服务商限流
4. **日志级别**：生产环境建议 `info`，调试时可改为 `debug`
5. **NAS 构建**：由于国内网络访问 Go 模块代理较慢，建议在 Mac 上使用 `go mod vendor` 打包依赖后上传
6. **配置文件**：所有配置通过 `configs/.env` 文件管理，docker-compose 使用 `env_file` 机制加载

---

<div align="center">

**Built with 💻 by [OpenCode](https://opencode.ai) + 🤖 Minimax M2.7**

*This project was created using OpenCode, an AI-powered coding assistant, with the Minimax M2.7 model.*

</div>
