## 本地开发运行

```text
配置环境   cp .env.example .env
启动依赖   docker compose up -d mysql redis
启动服务   go run cmd/server/main.go
存活检查   curl http://127.0.0.1:8080/health
依赖检查   curl http://127.0.0.1:8080/healthz
文档页     curl http://127.0.0.1:8080/docs
OpenAPI    curl http://127.0.0.1:8080/openapi.yaml
管理端文档 curl http://127.0.0.1:8080/openapi_manage.yaml
```

默认开发配置见 `configs/config.dev.yaml`：

- HTTP: `0.0.0.0:8080`
- MySQL: `127.0.0.1:13306`，库名 `tg_bot_relay`，用户 `root` / `demo`
- Redis: `127.0.0.1:16379`，密码 `demo`
- 超级管理员: 账号名默认 `superadmin`，密码默认 `demo`。可在 YAML 的 `admin.super_username`、`admin.super_password` 中配置，环境变量 `ADMIN_SUPER_USERNAME`、`ADMIN_SUPER_PASSWORD` 会覆盖 YAML。创建失败时只记录日志，服务继续启动
- 管理端登录锁定: 默认连续输错 5 次锁定 600 秒。可在 YAML 的 `admin.login_max_fails`、`admin.login_lock_seconds` 中配置，环境变量 `ADMIN_LOGIN_MAX_FAILS`、`ADMIN_LOGIN_LOCK_SECONDS` 会覆盖 YAML
- OpenAPI: `GET /docs` 打开接口文档页面。`GET /openapi.yaml` 是对外端文档，`GET /openapi_manage.yaml` 是管理端文档。默认开启，YAML 浏览器用 `text/plain` 内联展示，不直接下载。可在 YAML 的 `openapi.enabled` 中关闭，`.env` 的 `OPENAPI_ENABLED` 会覆盖 YAML。关闭后返回 404
- 加解密密钥: YAML 的 `crypto.secret`，环境变量 `CRYPTO_SECRET` 会覆盖 YAML。服务正式使用后不要修改此值，否则已加密数据无法解密
- Telegram 回调地址: YAML 的 `telegram.webhook_url`（对外根地址，如 `https://bot.yourdomain.com`），环境变量 `TELEGRAM_WEBHOOK_URL` 会覆盖 YAML。完整 URL 为根地址加上固定路径 `/tgwebhook/telegram{id}`。设置 Webhook 时只需传 `id`

端口规划见 [ports.md](ports.md)。容器外端口以 `1` 开头：`18080 -> 8080`、`13306 -> 3306`、`16379 -> 6379`。

定时任务：

```text
go run cmd/cron/main.go
```

## Docker 启动

Go 服务启动时用 `github.com/joho/godotenv` 加载工作目录下的 `.env`。已经设置的环境变量优先，不会被 `.env` 覆盖。

`docker-compose.yml` 读取项目根目录 `.env`：

- `MYSQL_IMAGE`、`REDIS_IMAGE`：MySQL / Redis 镜像
- `DB_PASSWORD`、`DB_NAME`、`DB_PORT`：MySQL 密码、库名、宿主机映射端口
- `REDIS_PASSWORD`、`REDIS_PORT`：Redis 密码、宿主机映射端口
- `HOST_HTTP_PORT`：HTTP 宿主机映射端口
- `SERVER_PORT`：进程监听端口，容器内为 `8080`
- `ADMIN_SUPER_USERNAME`、`ADMIN_SUPER_PASSWORD`：覆盖 YAML 中的超级管理员账号和密码。HTTP 服务启动时检查超级管理员是否存在，不存在则自动创建一条启用记录，已存在则不改动。账号名默认 `superadmin`，密码默认 `demo`。创建失败时只记录日志，服务继续启动
- `ADMIN_LOGIN_MAX_FAILS`、`ADMIN_LOGIN_LOCK_SECONDS`：管理端登录失败次数和锁定秒数，默认 `5` 和 `600`
- `OPENAPI_ENABLED`：是否提供 `GET /docs`、`GET /openapi.yaml`、`GET /openapi_manage.yaml`，默认 `true`。会覆盖 YAML 的 `openapi.enabled`
- `CRYPTO_SECRET`：加解密密钥，会覆盖 YAML 的 `crypto.secret`。服务正式使用后不要修改此值，否则已加密数据无法解密
- `TELEGRAM_WEBHOOK_URL`：Telegram 对外根地址，会覆盖 YAML 的 `telegram.webhook_url`；路径 `/tgwebhook/telegram{id}` 由服务拼接

`server` 和 `cron` 使用 `app` profile，启动时会把 `.env` 挂载到容器内 `/app/.env`。容器内会覆盖 `DB_HOST=mysql`、`DB_PORT=3306`、`REDIS_HOST=redis`、`REDIS_PORT=6379`，走 compose 内部网络。

只启动依赖：

```bash
cp .env.example .env
docker compose up -d mysql redis
```

启动完整栈（MySQL、Redis、server、cron）：

```bash
cp .env.example .env
docker compose --profile app up --build -d
```

查看状态和日志：

```bash
docker compose --profile app ps
docker compose --profile app logs -f server
```

健康检查：

```bash
curl http://127.0.0.1:18080/health
curl http://127.0.0.1:18080/healthz
curl http://127.0.0.1:18080/docs
curl http://127.0.0.1:18080/openapi.yaml
curl http://127.0.0.1:18080/openapi_manage.yaml
```

停止：

```bash
docker compose --profile app down
```
