# 架构说明

本服务按分层目录组织：handler → service → repository → model。第三方接口调用放在 `internal/thirdparty`。HTTP 入口在 `cmd/server`，定时任务入口在 `cmd/cron`。

## 当前能力

- 公开路由：`GET /`、`GET /health`、`GET /healthz`、`POST /tgwebhook/telegram%d`、`GET /docs`、`GET /openapi.yaml`、`GET /openapi_manage.yaml`
- `POST /tgwebhook/telegram%d` 接收 Telegram 回调。路径中的数字是 Bot id，例如 `/tgwebhook/telegram9`。id 能在 `tg_bot` 中匹配到记录时返回 HTTP 200，并在日志中打印收到的 body。Bot 不存在时返回 404
- `GET /health` 只返回进程存活，不探测 MySQL 和 Redis
- `GET /healthz` 探测 MySQL 和 Redis，依赖不可用时返回 503
- `GET /docs` 返回接口文档页面，页面读取对外端 `openapi.yaml` 和管理端 `openapi_manage.yaml`
- `GET /openapi.yaml` 返回 `openapidocs/openapi.yaml`，`GET /openapi_manage.yaml` 返回 `openapidocs/openapi_manage.yaml`。默认开启。YAML 响应为 `text/plain` 且 `Content-Disposition: inline`，浏览器直接展示，不下载文件。YAML 的 `openapi.enabled` 或环境变量 `OPENAPI_ENABLED` 可关闭文档，环境变量覆盖 YAML。关闭后这些文档路由不注册，访问返回 404
- 管理端登录：`POST /api/manage/v1/login`
- 管理端退出：`POST /api/manage/v1/logout`
- 管理员列表：`POST /api/manage/v1/admins`
- TG Bot 新增：`POST /api/manage/v1/bots`
- TG Bot 修改：`POST /api/manage/v1/bots/update`
- TG Bot 查询：`POST /api/manage/v1/bots/list`
- TG Bot 启用停用：`POST /api/manage/v1/bots/status`
- TG Bot 设置 Webhook：`POST /api/manage/v1/bots/webhook`
- 管理端登录校验中间件：`internal/middleware/manage_auth.go`
- 统一响应：`code` / `msg` / `data`
- MySQL 通过 `gocraft/dbr` 访问，启动时执行 `migrations/` 中的 SQL
- Redis 使用 `github.com/redis/go-redis/v9`
- 日志基于标准库 `log/slog`
- 启动时用 `github.com/joho/godotenv` 加载工作目录下的 `.env`，已存在的环境变量不会被覆盖
- 加解密密钥可在 YAML 的 `crypto.secret` 中配置，环境变量 `CRYPTO_SECRET` 会覆盖 YAML。服务正式使用后不要修改此值，否则已加密数据无法解密
- Telegram 回调地址模板可在 YAML 的 `telegram.webhook_url` 中配置，环境变量 `TELEGRAM_WEBHOOK_URL` 会覆盖 YAML。模板格式为 `https://bot.yourdomain.com/tgwebhook/telegram%d`，`%d` 替换为 Bot id

## 管理端账号表 `admin_account`

| 字段 | 说明 |
|------|------|
| id | 账号ID |
| username | 用户名 |
| password | 密码哈希 |
| name | 姓名 |
| created_at | 创建时间 |
| updated_at | 更新时间 |
| status | 状态，0 禁用，1 正常 |
| is_super_admin | 是否超级管理员，0 否，1 是 |

超级管理员账号和密码可在 YAML 的 `admin.super_username`、`admin.super_password` 中配置，账号名默认 `superadmin`，密码默认 `demo`。环境变量 `ADMIN_SUPER_USERNAME`、`ADMIN_SUPER_PASSWORD` 会覆盖 YAML。HTTP 服务启动并完成迁移后检查是否已有超级管理员：没有则创建一条启用记录，密码以 bcrypt 哈希入库；已有则保持原记录。创建失败时只记录日志，服务继续启动。

## TG Bot 配置表 `tg_bot`

| 字段 | 说明 |
|------|------|
| id | 自增ID |
| secret_token | Secret Token，必须，用于 `X-Telegram-Bot-Api-Secret-Token` 验证 |
| name | Bot 显示名称，可选 |
| bot_token | Bot Token，必须，使用 `utils.Encrypt` 加密后存储 |
| relay_url | 中转地址，收到 TG 内容后转发到该地址 |
| remark | 备注，可选 |
| created_at | 创建时间 |
| updated_at | 更新时间 |
| status | 状态，0 禁用，1 正常 |

`secret_token` 唯一。读取时由仓储解密 `bot_token`，接口响应不返回该字段。

管理端 Bot 接口都需要登录 token：

- `POST /api/manage/v1/bots` 新增。`secret_token`、`bot_token` 必须，`name`、`relay_url`、`remark` 可选。`relay_url` 非空时必须是 `http` 或 `https`。新建后状态为启用
- `POST /api/manage/v1/bots/update` 修改。必须传 `id`。`secret_token`、`name`、`relay_url`、`remark` 传入才更新；`relay_url` 非空时必须是 `http` 或 `https`；`bot_token` 传入时重新加密保存，不传则保持原 Token
- `POST /api/manage/v1/bots/list` 查询。支持 `page`、`page_size`、`id`、`name`、`secret_token`、`status`。`name` 模糊搜索，其余精确匹配。空 body 使用默认分页
- `POST /api/manage/v1/bots/status` 启用或停用。`status` 为 0 停用，1 启用
- `POST /api/manage/v1/bots/webhook` 设置 Telegram Webhook。必须传 `id`。回调地址由 `telegram.webhook_url` 模板和该 `id` 生成，例如 id 为 1 时是 `https://bot.yourdomain.com/tgwebhook/telegram1`。`sync` 表示是否同步调用 Telegram `setWebhook`，不传时默认同步。同步调用失败返回 400；异步调用立即返回，失败只记日志

`secret_token` 重复时返回 400，Bot 不存在时返回 404。

设置 Webhook 时，把传给 `setWebhook` 的参数和方法返回结果写入 `telegram_api_log`。参数里的 `secret_token` 记为 `***`，返回结果和错误信息里的 Bot Token 也会去掉。写日志失败只记应用日志，不影响 Webhook 设置结果。

## Telegram API 调用日志表 `telegram_api_log`

| 字段 | 说明 |
|------|------|
| id | 自增ID |
| bot_id | TG Bot ID |
| api_method | tgbotapi 方法，例如 `setWebhook` |
| request_params | 传给 tgbotapi 的参数 |
| response_result | tgbotapi 方法返回结果 |
| success | 方法是否成功，0 失败，1 成功 |
| error_message | tgbotapi 方法返回的错误 |
| created_at | 创建时间 |
| updated_at | 更新时间 |

## 管理端登录 token 表 `admin_login_token`

| 字段 | 说明 |
|------|------|
| id | 主键ID |
| admin_id | 账号ID |
| token | 登录 token，使用 `utils.Encrypt` 加密后存储 |
| expires_at | 过期时间，NULL 表示不过期 |
| status | 状态，0 失效，1 有效 |
| created_at | 创建时间 |
| updated_at | 更新时间 |

## 管理端登录

`POST /api/manage/v1/login` 接收 JSON `username`、`password`。校验通过后用 `pkg/utils` 的 snowflake `UUID` 生成 token，加密后写入 `admin_login_token`，接口返回明文 token。当前 token 的 `expires_at` 为 NULL，表示不过期。

密码连续错误默认 5 次后锁定 10 分钟。次数和锁定秒数可在 YAML 的 `admin.login_max_fails`、`admin.login_lock_seconds` 中配置，环境变量 `ADMIN_LOGIN_MAX_FAILS`、`ADMIN_LOGIN_LOCK_SECONDS` 会覆盖 YAML。锁定期间即使密码正确也拒绝登录。登录成功后清除失败计数。

## 管理端退出

`POST /api/manage/v1/logout` 需要登录 token。退出后把当前 token 的 `status` 改为 0，这个 token 立即失效。同一账号此前登录留下的其他 token 不受影响。未登录或 token 无效时返回 401。

## 管理员列表

`POST /api/manage/v1/admins` 返回管理员分页列表，入参为 JSON。除登录外，`/api/manage/v1` 下的接口都经过管理端登录中间件。请求头需要 `Authorization: Bearer <token>`，也兼容请求头 `token`。token 来自登录接口。未登录或 token 无效时返回 401。JSON 字段 `page` 默认 1，`page_size` 默认 20，最大 100。支持按 `name`、`username` 模糊搜索，按 `status`、`is_super_admin` 精确筛选，并支持时间过滤。`start_time`、`end_time` 过滤 `created_at`，`updated_start_time`、`updated_end_time` 过滤 `updated_at`。时间可用 `2006-01-02`、`2006-01-02 15:04:05`、RFC3339 或 Unix 秒；只传日期时，开始时间取当天 00:00:00，结束时间取当天 23:59:59。这些条件可以同时使用，不传或空 body 则不过滤。`status` 和 `is_super_admin` 不传或传 `-1` 都表示不限，默认值是不限。`status` 为 `0` 查禁用，`1` 查正常；`is_super_admin` 为 `0` 查非超级管理员，`1` 查超级管理员。其他值返回 400。时间格式错误，或开始时间晚于结束时间时返回 400。列表字段包含 id、username、name、status、is_super_admin、created_at、updated_at，不返回密码。

C 端与管理端业务路由分别预留在 `internal/router/to_c.go` 与 `internal/router/to_manage.go`。
