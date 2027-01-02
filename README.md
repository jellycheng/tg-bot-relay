# tg-bot-relay

一个轻量级、高可用的 Telegram Bot API 中继网关，支持多 Bot 路由分发、请求鉴权与异步处理，适用于生产环境下的统一入口管理。

# 项目简介

Telegram Bot API Relay 是一个基于 Go 语言开发的反向代理/中继服务，用于统一管理多个 Telegram Bot 的 Webhook 回调。它将 Telegram 服务器推送的消息请求，按照路由规则分发到后端不同的业务服务，同时提供安全校验、限流、日志与监控能力。

# 核心特性

- 多 Bot 路由：基于 URL 路径或 Token 自动识别并分发到对应后端服务
- 安全鉴权：校验 X-Telegram-Bot-Api-Secret-Token，防伪造请求
- 异步处理：快速响应 Telegram，业务逻辑异步执行，避免超时重试
- 幂等去重：基于 update_id 去重，防止 Telegram 重试导致重复消费
- 可观测性：内置结构化日志与健康检查

# 目录结构

```
.
├── cmd/server            # HTTP 服务入口
├── cmd/cron              # 定时任务入口
├── configs               # config.dev.yaml / config.prod.yaml
├── internal              # handler / service / repository / model / router / thirdparty
├── manage                # 配套的管理后台
├── migrations            # sql-migrate 迁移文件
├── pkg                   # logger / db / redis / response / utils
└── openapidocs           # 对外端 openapi.yaml、管理端 openapi_manage.yaml、文档页 docs.html
```

# 快速开始

先复制环境文件。超级管理员账号和密码可写在 YAML 的 `admin.super_username`、`admin.super_password`，账号名默认 `superadmin`，密码默认 `demo`；`.env` 中的 `ADMIN_SUPER_USERNAME` 与 `ADMIN_SUPER_PASSWORD` 会覆盖 YAML。加解密密钥写在 YAML 的 `crypto.secret`，`.env` 的 `CRYPTO_SECRET` 会覆盖 YAML。服务正式使用后不要修改此值，否则已加密数据无法解密。Telegram 对外根地址写在 YAML 的 `telegram.webhook_url`，`.env` 的 `TELEGRAM_WEBHOOK_URL` 会覆盖 YAML（如 `https://bot.yourdomain.com`）；路径 `/tgwebhook/telegram{id}` 由服务拼接：

```bash
cp .env.example .env
```

HTTP 服务启动时会检查超级管理员是否存在。不存在则按配置的账号和密码自动创建，已存在则不改动。创建失败时只记录日志，服务继续启动。

接口示例，管理端登录：

```bash
curl -X POST http://127.0.0.1:8080/api/manage/v1/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"demo"}'
```

密码连续错误默认 5 次后锁定 10 分钟，可用 `ADMIN_LOGIN_MAX_FAILS` 和 `ADMIN_LOGIN_LOCK_SECONDS` 调整。

更多接口见文档地址。本机 `go run` 打开 `http://127.0.0.1:8080/docs`，Docker 完整栈打开 `http://127.0.0.1:18080/docs`。

本地直接跑 Go 服务：

```bash
docker compose up -d mysql redis
go run cmd/server/main.go
```

用 Docker 构建或更新镜像，并在后台启动 MySQL、Redis、server 和 cron：

```bash
docker compose --profile app up --build -d
```

本机 `go run` 访问 `http://127.0.0.1:8080`。Docker 完整栈的宿主机端口是 `18080`。

`/health` 只检查进程是否存活，`/healthz` 会探测 MySQL 和 Redis。文档页默认展示对外端 `openapi.yaml`，也可切换到管理端 `openapi_manage.yaml`。这两个 YAML 默认开启，浏览器用 `text/plain` 内联打开，不直接下载文件。可在 YAML 的 `openapi.enabled` 或 `.env` 的 `OPENAPI_ENABLED` 中关闭文档；环境变量会覆盖 YAML。关闭后文档地址返回 404。

停止全部 compose 服务：

```bash
docker compose --profile app down
```

只构建指定服务镜像，不启动容器
```
docker compose --profile app build server cron

```

统一响应格式：

```json
{
  "code": 0,
  "msg": "ok",
  "data": {}
}
```

更多本地说明见 [docs/local_dev.md](docs/local_dev.md)，端口规划见 [docs/ports.md](docs/ports.md)。Nginx HTTPS 反向代理示例见 [docs/yourdomain.conf](docs/yourdomain.conf)，将 `/tgwebhook/` 转发到本机 `18080` 并透传 Telegram Secret Token。

# 架构设计

```
            ┌─────────────┐
            │  Telegram   │
            │   Server    │
            └──────┬──────┘
                   │ HTTPS (443)
                   ▼
┌──────────────────────────────────────────┐
│           Nginx / Ingress                │
│       TLS 终结 + 路径路由 + 限流            │
└──────────────────┬───────────────────────┘
                   │ HTTP (内网)
                   ▼
┌──────────────────────────────────────────┐
│         Bot API Relay (Go)               │
│                                          │
│  ┌──────────┐  ┌──────────┐  ┌────────┐  │
│  │ 鉴权中间件 │  │ 路由分发  │  │  去重   │  │
│  └──────────┘  └──────────┘  └────────┘  │
│                                          │
│  ┌────────────────────────────────────┐  │
│  │        异步处理队列 (Channel)        │  │
│  └────────────────────────────────────┘  │
└──────────┬───────────┬───────────────────┘
           │           │
           ▼           ▼
    ┌──────────┐ ┌──────────┐
    │  Bot A   │ │  Bot B   │
    │ 后端服务  │ │  后端服务  │
    └──────────┘ └──────────┘

```
