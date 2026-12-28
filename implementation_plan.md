# 复刻计划：feedsystem_video_go → `d:\Golang项目\feed_video`

> 目标：把开源项目 [LeoninCS/feedsystem_video_go](https://github.com/LeoninCS/feedsystem_video_go)（commit `7c1c27d`）**一小步一小步**地重新写一遍。每一步都由我给出代码和讲解，**你自己手敲**，再运行验收命令确认结果。

## 已确认的约定（来自你的回答）

| 事项 | 决定 |
|---|---|
| 代码谁来写 | 我给出代码和讲解，**你手敲**进文件 |
| 前端 | 先逐步复刻后端；前端放到最后，**直接复用原项目 frontend**，对接你的后端做验证 |
| 和原项目共存 | 跑复刻版时**停掉原项目的应用层**（backend / worker / frontend），复刻版用**完全相同的端口和配置** |
| Go module 名 | `feed_video` |
| 回滚 | 本地 git，每个增量一个 commit + tag（如 `m1.2`），回滚用 `git reset --hard` |

## 我已经核实过的环境情况

| 项目 | 结果 | 说明 |
|---|---|---|
| Go | `go1.27.0 windows/amd64` | 原项目要求 1.24.5，更高版本可以用 |
| GOPROXY | `https://goproxy.cn,direct` | 国内下载依赖不会卡 |
| Docker | `29.7.2 Docker Desktop`，正在运行 | ✅ |
| Node / npm | `v24.14.0` / `11.9.0` | 前端阶段要用 |
| 原项目 | 已在 `D:\Golang项目\feedsystem_video_go`，compose 6 个容器**已健康运行 19 小时**，`/healthz` 返回 `{"status":"ok"}`，前端返回 HTTP 200 | M0 大部分已经就绪 |
| 原项目测试 | `go vet ./...` 通过；`go test -count=1 ./...` 有 3 个包 `ok`（redis、observability、video） | 本机**没有 gcc**，所以 CI 用的 `-race` 在本机跑不了，属正常情况 |
| 本机 3306 端口 | 被**本地安装的 mysqld** 占用（不是 Docker） | ⚠️ 复刻版必须连 **3307**（Docker 里的 MySQL），见风险点 R1 |
| bash | 没有 | 原项目的 `start.sh` 在你的电脑上跑不了，我们全部用 PowerShell 命令代替 |

---

## 一、项目整体架构简述

用一句话说：**这是一个"短视频版的抖音后端"**。用户可以注册登录、发视频、点赞、评论、关注别人，然后刷"推荐流/关注流/热榜"。

```mermaid
flowchart LR
    FE["前端 Vue3 (5173)"] -->|"/api 反向代理"| API
    subgraph API["API 进程 cmd/main.go (8080)"]
        R["路由 router.go"] --> MW["中间件: JWT鉴权 / 软鉴权 / 限流"]
        MW --> H["handler 处理请求"]
        H --> S["service 业务逻辑"]
        S --> RP["repo 读写数据库"]
        OB["outbox 轮询 + timeline 消费者 + 通知消费者 + SSE"]
    end
    RP --> DB[("MySQL 3307 (必需)")]
    S --> RD[("Redis 6379 (可选: 缓存/热榜/限流)")]
    S -->|"发布事件"| MQ[["RabbitMQ 5672 (可选)"]]
    MQ --> WK["Worker 进程 cmd/worker"]
    WK -->|"异步落库"| DB
    WK -->|"更新热度"| RD
    MQ --> OB
```

**初学者版解释：**

- **分层**：每个业务模块都分 4 层，像餐厅：`handler` = 服务员（收单、回话），`service` = 厨师（做业务判断），`repo` = 仓库管理员（只管读写数据库），`entity` = 菜单（数据长什么样）。
- **MySQL 是必须的**：连不上，程序直接退出。
- **Redis 和 RabbitMQ 是可选的**：连不上时程序会打印 "disabled" 然后**降级**（比如点赞不走消息队列，直接写数据库）。这个设计对我们复刻非常友好：**可以先不写 Redis/MQ，把功能跑通，再一层层加上去**。
- **两个 Go 程序**：`cmd/main.go`（API 服务）和 `cmd/worker/main.go`（后台消费消息的工人）。

## 二、最小可运行闭环

> **只需要 MySQL + API 进程**，不需要 Redis、RabbitMQ、Worker、前端：
>
> **注册 → 登录拿到 token → 带 token 发布一个视频（填视频 URL 字符串即可）→ 调用 `/feed/listLatest` 能看到刚发的视频**

在复刻版中，这个闭环会在 **M7.1** 完成（账号 → 视频发布 → Feed 最新流）。之前的 M1–M5 先把"账号 + 鉴权"这条线做扎实，并建立"写代码 → 验收 → 提交"的节奏。

## 三、关键模块清单

| 模块 | 原项目目录 | 作用 | 依赖 | 复刻阶段 |
|---|---|---|---|---|
| 配置 | `internal/config` | 读 yaml + 环境变量覆盖 | yaml.v3 | M1 |
| 路由 | `internal/http` | 把 URL 映射到 handler，组装所有模块 | gin | M1 起逐步扩充 |
| 数据库 | `internal/db` | 连接 MySQL、自动建表 | gorm | M2 |
| 错误分类 | `internal/apierror` | 把错误翻译成 HTTP 状态码 | — | M2 |
| 账号 | `internal/account` | 注册/登录/改名/改密/登出/资料 | bcrypt | M2–M3 |
| JWT | `internal/auth` + `middleware/jwt` | 签发与校验 token、强/软鉴权 | golang-jwt | M3 |
| 视频 | `internal/video/video_*` | 发布、作者作品、详情、话题标签 | — | M6、M12 |
| Feed | `internal/feed` | 最新流、点赞榜、热榜、关注流、话题流、游标分页 | 视频/点赞/关注 | M7、M11 |
| Redis 封装 | `middleware/redis` | 缓存、分布式锁、ZSet、计数 | go-redis | M8 |
| 限流 | `middleware/ratelimit` | 按 IP / 账号限制频率 | Redis | M8 |
| 点赞 | `internal/video/like_*` | 点赞/取消/是否已赞/已赞列表 | 视频 | M9 |
| 评论 | `internal/video/comment_*` | 发布/删除/列表、@提及 | 视频 | M10 |
| 关注 | `internal/social` | 关注/取关/粉丝/关注列表 | 账号 | M10 |
| 上传 | `video_handler` + `chunk_*` | 普通上传、5MB 分片上传、断点续传 | Redis | M12 |
| 消息队列 | `middleware/rabbitmq` | Topic 交换机、DLX 死信 | amqp091 | M13 |
| Worker | `cmd/worker` + `internal/worker` | 异步落库、热度、outbox、timeline | MQ | M13 |
| 通知 / 私信 | `internal/worker/ssehub.go`、`notificationworker.go`、`internal/message` | SSE 实时推送、通知列表、私信 | MQ | M14 |
| 可观测性 | `internal/observability` | pprof 性能分析 | — | M15 |
| 部署 | `Dockerfile`、`docker-compose.yml` | 容器化 | Docker | M15 |
| 前端 | `frontend/` | Vue3 页面（复用） | Node | M16 |

## 四、复刻风险点

| 编号 | 风险 | 为什么危险 | 应对 |
|---|---|---|---|
| R1 | **3306 被本地 MySQL 占用** | 原项目默认 `config.yaml` 写的是 3306，会连到你本地的 MySQL，报 `Access denied` | 复刻版 `configs/config.yaml` 一开始就写 **3307**（等同原项目的 `config.compose-local.yaml`） |
| R2 | **端口冲突 8080** | 原项目 backend 容器占着 8080，复刻版启动会报 `bind: Only one usage of each socket address` | 每次跑复刻版前执行"切换到复刻模式"命令（见附录 A） |
| R3 | **共用同一个数据库 `feedsystem`** | 你选择了"完全相同的配置"，复刻版会看到原项目的数据；用户名唯一，重名会注册失败 | 复刻版测试用户统一用 `r_` 前缀（如 `r_u1`）；`AutoMigrate` 只会加列不会删数据，安全 |
| R4 | **原项目 Worker 抢消息** | 到 M13 引入 MQ 后，如果原项目 worker 还在跑，会把复刻版发的消息消费掉 | "切换到复刻模式"命令里**同时停掉 worker** |
| R5 | **JWT_SECRET 没设置** | 原代码在没设置时会随机生成密钥，**重启后所有 token 失效** | M3.1 起在 `backend/.env` 里写 `JWT_SECRET=feedsystem-dev-secret-key`（.env 不提交 git） |
| R6 | **原源码部分中文注释是乱码** | 如 `video_service.go`、`outboxworker.go` 里有 `浜嬪姟淇濊瘉...` 这样的乱码（原作者编码问题） | 我给你代码时会把注释改写成正常中文；文件统一保存为 **UTF-8** |
| R7 | **PowerShell 5.1 的坑** | `curl` 是 `Invoke-WebRequest` 的别名；JSON 引号难写；中文请求体会乱码；4xx 会直接抛异常看不到返回体 | 统一使用附录 B 的 `api` 辅助函数；需要 curl 时写 `curl.exe` |
| R8 | **原项目本身的"怪行为"** | 例如：密码错误返回 **500** 而不是 401；refresh token 查不到缓存时会**全表扫描** | M0–M4 **先忠实复刻**（保证与前端兼容），M5 再列为"已知问题"，可选修复 |
| R9 | **`-race` 跑不了** | 需要 cgo + gcc，本机没有 | 本地用 `go test -count=1`；需要时再装 gcc，不阻塞计划 |
| R10 | **Windows 防火墙弹窗** | `go run` 每次生成新 exe，第一次监听端口可能弹窗 | 点"允许"；不影响本机访问 |
| R11 | **手敲错误** | 手敲最常见：漏字母、大小写错、中文引号 | 每步先跑 `gofmt -l .` 和 `go build ./...`，把报错原文贴给我 |
| R12 | **限流额度被提前用掉** | 原项目注册接口 5 次/小时/IP，共用同一个 Redis | M0 里少注册几次；M8.3 验收前我会教你清理限流 key |

---

## 五、每一轮的固定流程（务必遵守）

```mermaid
flowchart LR
    A["1 我讲概念 + 给代码"] --> B["2 你手敲保存 UTF-8"]
    B --> C["3 gofmt -l . / go build ./... / go vet ./..."]
    C --> D["4 跑验收命令"]
    D -->|"输出符合预期"| E["5 git commit + git tag"]
    D -->|"不符合"| F["把完整报错贴给我"]
    F --> B
```

- **一轮只做一个增量**，你说"通过"之前，不进入下一个。
- **每个增量最多改 4 个文件**（`go.mod`/`go.sum` 由 `go get` 自动改，不计入）。
- 第 3 步三条命令的**预期输出：什么都不打印**（没有输出 = 没有问题）。
- 第 5 步的提交命令（在 `d:\Golang项目\feed_video` 下执行）：

```powershell
git add -A
git commit -m "m1.2: hello gin healthz"
git tag m1.2
```

- **回滚**（放弃当前增量所有改动，回到上一个 tag）：

```powershell
git reset --hard m1.1   # 把已跟踪文件恢复到 m1.1
git clean -fd           # 删除本增量新建的、未提交的文件（.env 等被忽略的文件不会被删）
```

---

## 六、分阶段增量计划

> 表格中的 `api ...` 命令来自附录 B 的辅助函数；"复刻模式"命令见附录 A。
> 目录约定：仓库根 `d:\Golang项目\feed_video`，Go 代码都在 `backend\` 下（与原项目一致，方便 M15/M16 复用 Docker 和前端）。下文"backend 下"指先执行 `cd d:\Golang项目\feed_video\backend`。

### M0：跑通原项目（不改任何文件）

| 阶段 | 目标 | 改动范围 | 验收命令 | 预期输出 | 风险 | 回滚方式 |
|---|---|---|---|---|---|---|
| M0.1 | 确认工具都装好了 | 无 | `go version; docker version --format '{{.Server.Version}}'; node -v` | `go version go1.27.0 windows/amd64`、`29.7.2`、`v24.14.0` | Docker Desktop 没启动会卡住 → 先打开 Docker Desktop | 无需回滚 |
| M0.2 | 确认原项目在运行 | 无 | `cd D:\Golang项目\feedsystem_video_go; docker compose ps; curl.exe -s http://localhost:8080/healthz` | 6 个服务 `Up ... (healthy)`；`{"status":"ok"}`；浏览器打开 http://localhost:5173 能看到页面 | 容器没起来 → `docker compose up -d` | 无需回滚 |
| M0.3 | 跑原项目自带测试 | 无 | `cd D:\Golang项目\feedsystem_video_go\backend; go vet ./...; go test -count=1 ./...` | vet 无输出；`ok feedsystem_video_go/internal/middleware/redis`、`ok .../observability`、`ok .../video`，其余 `[no test files]` | 不要加 `-race`（R9） | 无需回滚 |
| M0.4 | 用接口亲手走一遍"最小闭环" | 无（附录 B 函数粘贴进当前终端，仅本次会话有效） | `api /account/register @{username='r_demo';password='123456'}` → `api /account/login @{username='r_demo';password='123456'}` → `$T=$LAST.token` → `api /video/publish @{title='hello';play_url='http://e.com/a.mp4';cover_url='http://e.com/a.jpg'} $T` → `api /feed/listLatest @{limit=5}` | 依次：`HTTP 200 {"message":"account created"}`；`HTTP 200 {"token":"eyJhbGciOiJIUzI1NiIs...","refresh_token":"<64位十六进制>","account_id":<数字>,"username":"r_demo"}`；`HTTP 200 {"id":<数字>,...,"title":"hello",...}`；`HTTP 200 {"video_list":[{...,"title":"hello",...}],"next_time":...,"has_more":...}` | 重复注册返回 500 Duplicate entry → 直接登录即可；返回 429 → 限流，换用已有用户 | 无需回滚 |
| M0.5 | 练习"切换开关" | 无 | 附录 A"切换到复刻模式"，然后 `curl.exe -s -m 3 http://localhost:8080/healthz; $LASTEXITCODE`；再执行"切回原项目"，再 curl 一次 | 第一次：无 JSON 输出，退出码 `7`（连不上）；第二次：`{"status":"ok"}` | 停错了服务（把 mysql 停了）→ `docker compose start mysql` | 执行"切回原项目" |

### M1：最小骨架

| 阶段 | 目标 | 改动范围 | 验收命令 | 预期输出 | 风险 | 回滚方式 |
|---|---|---|---|---|---|---|
| M1.1 | 建仓库 + Go 模块 + 辅助脚本 | 新建 `.gitignore`、`backend\go.mod`（`go mod init feed_video` 生成）、`scripts\api.ps1`（附录 B 内容） | `cd d:\Golang项目\feed_video; git init; cd backend; go mod init feed_video; go env GOMOD; cd ..; git add -A; git commit -m "m1.1: init"; git tag m1.1; git log --oneline` | `go: creating new go.mod: module feed_video`；`D:\Golang项目\feed_video\backend\go.mod`；`<hash> (HEAD -> master, tag: m1.1) m1.1: init` | git 提示没有 user.name → 按提示 `git config --global user.name "你的名字"` 和 `user.email` | 删除 `feed_video` 下的 `.git` 文件夹和新文件即可（第一个增量） |
| M1.2 | 用 Gin 起一个 HTTP 服务，只有 `/healthz` | 新建 `backend\cmd\main.go`；`go get github.com/gin-gonic/gin@v1.11.0` | 先"切换到复刻模式"；backend 下 `go run ./cmd`；另开一个终端 `curl.exe -s http://localhost:8080/healthz` | 服务端：`[GIN-debug] GET /healthz --> main.main.func1 (3 handlers)` 和 `Listening and serving HTTP on :8080`；客户端：`{"status":"ok"}` | 端口占用（R2）；防火墙弹窗（R10）；`go get` 超时 → 检查 GOPROXY | `git reset --hard m1.1; git clean -fd` |
| M1.3 | 从 yaml 读配置（端口、MySQL、Redis、MQ 地址） | 新建 `backend\internal\config\loadconfig.go`、`backend\configs\config.yaml`（**MySQL 端口 3307**）；改 `cmd\main.go` | backend 下 `go run ./cmd` | `Loading config from configs/config.yaml`、`Config loaded from file: configs/config.yaml`、`Server is running on port 8080`；healthz 仍返回 `{"status":"ok"}` | 不在 backend 目录运行 → 打印 `not found, using default local config`（会用 3306，见 R1） | `git reset --hard m1.2; git clean -fd` |
| M1.4 | 把路由从 main 拆到独立包 | 新建 `backend\internal\http\router.go`（`SetRouter()`）；改 `cmd\main.go` | backend 下 `go build ./...; go run ./cmd`；curl healthz | build 无输出；`[GIN-debug] GET /healthz --> feed_video/internal/http.SetRouter.func1`；`{"status":"ok"}` | 包名 `http` 和标准库重名 → main 里用别名 `apphttp` 导入 | `git reset --hard m1.3; git clean -fd` |

### M2：核心数据流（请求 → handler → service → repo → MySQL）

| 阶段 | 目标 | 改动范围 | 验收命令 | 预期输出 | 风险 | 回滚方式 |
|---|---|---|---|---|---|---|
| M2.1 | 连接 Docker 里的 MySQL | 新建 `backend\internal\db\db.go`（`NewDB`、`CloseDB`）；改 `cmd\main.go`；`go get gorm.io/gorm@v1.31.1 gorm.io/driver/mysql@v1.6.0` | backend 下 `go run ./cmd` | 没有 `Failed to connect database`，正常出现 `Server is running on port 8080` | `Access denied for user 'root'@'localhost'` → 连到了本地 3306（R1）；`connectex: No connection could be made` → mysql 容器没启动 | `git reset --hard m1.4; git clean -fd` |
| M2.2 | 定义账号表结构并自动建表 | 新建 `backend\internal\account\entity.go`；改 `db\db.go`（加 `AutoMigrate(&account.Account{})`）、`cmd\main.go` | 启动后执行 `docker exec feedsystem_video_go-mysql-1 mysql -uroot -p123456 -e "DESC feedsystem.accounts"` | 一行密码警告（正常）+ 字段 `id`、`username`、`password`、`token`、`refresh_token`、`avatar_url`、`bio` | 表原本就存在（原项目建的），AutoMigrate 不会破坏数据（R3） | `git reset --hard m2.1; git clean -fd` |
| M2.3 | 写仓储层（只管读写数据库）+ 错误分类 | 新建 `backend\internal\account\repo.go`（`CreateAccount`/`FindByID`/`FindByUsername`）、`backend\internal\apierror\errors.go` | backend 下 `go build ./...; go vet ./...`；再 `go run ./cmd` 确认能启动 | build/vet 无输出；服务照常启动 | 写了但没被调用的代码只能靠编译检查，这是正常的 | `git reset --hard m2.2; git clean -fd` |
| M2.4 | **第一条完整数据流：注册** | 新建 `account\service.go`（bcrypt 加密）、`account\handler.go`；改 `http\router.go`（`SetRouter(db)` + `POST /account/register`）、`cmd\main.go`；`go get golang.org/x/crypto@v0.40.0` | 先 `. .\scripts\api.ps1`；`api /account/register @{username='r_u1';password='123456'}`，再执行一次同样命令；然后 `docker exec feedsystem_video_go-mysql-1 mysql -uroot -p123456 -e "SELECT id,username,LEFT(password,7) FROM feedsystem.accounts WHERE username='r_u1'"` | 第一次 `HTTP 200 {"message":"account created"}`；第二次 `HTTP 500 {"error":"Error 1062 (23000): Duplicate entry 'r_u1' for key 'accounts.username'"}`；SQL 显示 `$2a$10$`（说明密码已加密） | 字段 tag 写错（如 `json:"usename"`）→ 用户名为空 | `git reset --hard m2.3; git clean -fd` |
| M2.5 | 查询接口 | 改 `account\service.go`、`account\handler.go`、`http\router.go`（`/account/findByID`、`/account/findByUsername`） | `api /account/findByUsername @{username='r_u1'}`；`api /account/findByID @{id=<上一步的id>}`；`api /account/findByUsername @{username='r_nobody'}` | `HTTP 200 {"id":<数字>,"username":"r_u1"}`（**看不到 password**，因为 `json:"-"`）；同上；`HTTP 500 {"error":"record not found"}`（原项目行为，R8） | — | `git reset --hard m2.4; git clean -fd` |

### M3：第一个功能模块——登录与 JWT 鉴权

> 这一阶段**先不接 Redis**（原项目 Redis 不可用时就是查数据库兜底），M8 再把缓存加回来。

| 阶段 | 目标 | 改动范围 | 验收命令 | 预期输出 | 风险 | 回滚方式 |
|---|---|---|---|---|---|---|
| M3.1 | JWT 工具：生成/解析 token；`.env` 加载 | 新建 `backend\internal\auth\jwt.go`、`backend\.env`（`JWT_SECRET=feedsystem-dev-secret-key`，不提交）；改 `cmd\main.go`（`godotenv.Load()`）；`go get github.com/golang-jwt/jwt/v5@v5.3.0 github.com/joho/godotenv@v1.5.1` | backend 下 `go build ./...; go vet ./...; go run ./cmd`；`git status --short` | 无 `.env not found` 日志；`git status` **不出现** `.env`（被忽略） | 忘记设密钥 → 重启后 token 全失效（R5） | `git reset --hard m2.5; git clean -fd` |
| M3.2 | 登录接口 | 改 `account\repo.go`（`Login`/`Logout` 写 token 字段）、`account\service.go`、`account\handler.go`、`http\router.go` | `api /account/login @{username='r_u1';password='123456'}`；`$T=$LAST.token; $RT=$LAST.refresh_token`；`api /account/login @{username='r_u1';password='bad'}` | `HTTP 200 {"token":"eyJhbGciOiJIUzI1NiIs...","refresh_token":"<64位十六进制>","account_id":<数字>,"username":"r_u1"}`；`HTTP 500 {"error":"crypto/bcrypt: hashedPassword is not the hash of the given password"}`（原项目行为，R8） | token 有效期只有 **15 分钟**，过期后重新登录 | `git reset --hard m3.1; git clean -fd` |
| M3.3 | JWT 中间件 + 登出（第一个"需要登录"的接口） | 新建 `backend\internal\middleware\jwt\jwt.go`（`JWTAuth`、`GetAccountID`）；改 `account\service.go`、`account\handler.go`、`http\router.go`（受保护分组 + `/account/logout`） | `api /account/logout @{}`（不带 token）；`api /account/logout @{} $T`；再执行一次 `api /account/logout @{} $T` | `HTTP 401 {"error":"missing authorization header"}`；`HTTP 200 {"message":"account logged out"}`；`HTTP 401 {"error":"token has been revoked"}` | 包名 `jwt` 与库重名 → 导入库时用别名 | `git reset --hard m3.2; git clean -fd` |
| M3.4 | 改名（改名后旧 token 作废） | 改 `account\repo.go`（`RenameWithToken`）、`account\service.go`、`account\handler.go`、`http\router.go` | 重新登录拿 `$T`；`api /account/rename @{new_username='r_u1b'} $T`；`api /account/rename @{new_username='r_demo'} $LAST.token` | `HTTP 200 {"token":"eyJ..."}`；改成已存在用户名时 `HTTP 409 {"error":"username already exists"}` | 判断 MySQL 1062 错误需要 `go-sql-driver/mysql` 包 | `git reset --hard m3.3; git clean -fd` |
| M3.5 | 刷新 token + 修改密码 | 改 `account\repo.go`（`UpdateToken`/`ChangePassword`/`FindAll`）、`account\service.go`、`account\handler.go`、`http\router.go` | 登录拿 `$RT`；`api /account/refresh @{refresh_token=$RT}`；`api /account/changePassword @{username='r_u1b';old_password='123456';new_password='654321'}`；用新密码登录 | `HTTP 200 {"token":"eyJ...","refresh_token":"","account_id":<数字>,"username":"r_u1b"}`；`HTTP 200 {"message":"successfully password changed"}`；新密码登录 `HTTP 200` | refresh 的数据库兜底是全表扫描（R8，M5 记录） | `git reset --hard m3.4; git clean -fd` |
| M3.6 | 更新个人资料 | 改 `account\repo.go`（`UpdateFields`）、`account\service.go`、`account\handler.go`、`http\router.go` | `api /account/updateProfile @{bio='hello replica'} $T`；`api /account/findByID @{id=<id>}` | `HTTP 200 {"message":"profile updated"}`；`HTTP 200 {"id":<id>,"username":"r_u1b","bio":"hello replica"}` | 头像上传涉及文件存储，放到 M12 | `git reset --hard m3.5; git clean -fd` |

### M4：测试

| 阶段 | 目标 | 改动范围 | 验收命令 | 预期输出 | 风险 | 回滚方式 |
|---|---|---|---|---|---|---|
| M4.1 | JWT 单元测试（生成→解析、篡改失败） | 新建 `backend\internal\auth\jwt_test.go` | backend 下 `go test ./internal/auth -v -count=1` | `--- PASS: TestGenerateAndParse`、`--- PASS: TestTamperedToken`、`PASS`、`ok feed_video/internal/auth` | 测试里要先 `t.Setenv("JWT_SECRET", ...)` | `git reset --hard m3.6; git clean -fd` |
| M4.2 | 错误分类的表驱动测试 | 新建 `backend\internal\apierror\errors_test.go` | `go test ./internal/apierror -v -count=1` | 每个子用例 `--- PASS`，最后 `ok feed_video/internal/apierror` | — | `git reset --hard m4.1; git clean -fd` |
| M4.3 | 中间件测试（用 httptest，不需要数据库） | 新建 `backend\internal\middleware\jwt\jwt_test.go` | `go test ./internal/middleware/jwt -v -count=1` | 缺 header / 格式错 / token 无效 3 个用例均 `PASS`，返回码 401 | 只测"在查库之前就拒绝"的分支，所以 repo 传 nil 是安全的 | `git reset --hard m4.2; git clean -fd` |
| M4.4 | 接口冒烟脚本（以后每个增量都能一键回归） | 新建 `scripts\smoke.ps1`（注册随机用户→登录→登出→旧 token 被拒） | 服务运行中，仓库根执行 `powershell -ExecutionPolicy Bypass -File .\scripts\smoke.ps1` | 每步一行 `[PASS] ...`，最后 `ALL PASS` | 执行策略限制 → 已用 `-ExecutionPolicy Bypass` | `git reset --hard m4.3; git clean -fd` |

### M5：重构与文档

| 阶段 | 目标 | 改动范围 | 验收命令 | 预期输出 | 风险 | 回滚方式 |
|---|---|---|---|---|---|---|
| M5.1 | 行为不变的小重构：抽取 handler 里重复的"绑定 JSON + 返回错误"代码 | 改 `account\handler.go` | `go test -count=1 ./...`；`smoke.ps1` | 全部 `ok`；`ALL PASS`（行为完全不变） | 重构不能改返回内容，否则以后前端会出问题 | `git reset --hard m4.4; git clean -fd` |
| M5.2 | 写复刻版 README：怎么启动、进度表、与原项目差异、已知问题（R8） | 新建 `README.md` | `git show --stat m5.2` | 只显示 `README.md` 一个文件的改动 | — | `git reset --hard m5.1; git clean -fd` |

### M6 之后：按同样节奏复刻剩余功能（直到"整个项目"）

> M0–M5 建立了"一个模块怎么写、怎么测、怎么提交"的模板，后面每个模块都照这个模板来。下表先给出每个增量的范围和验收要点；**轮到某个增量时，我会像上面一样给出完整的命令和预期输出**。

| 阶段 | 目标 | 改动范围（≤4 文件） | 验收命令 | 预期输出 | 风险 | 回滚方式 |
|---|---|---|---|---|---|---|
| M6.1 | 视频实体 + 仓储 + 建表 | `video\video_entity.go`、`video\video_repo.go`、`db\db.go` | `DESC feedsystem.videos` | 有 `likes_count`、`popularity`、`create_time` 等列 | 联合索引 tag 很长，易敲错 | `git reset --hard m5.2; git clean -fd` |
| M6.2 | 发布视频（事务里同时写 outbox 表） | `video\video_service.go`、`video\video_handler.go`、`http\router.go` | `api /video/publish @{title='v1';play_url='http://e.com/1.mp4';cover_url='http://e.com/1.jpg'} $T` | `HTTP 200 {"id":..,"title":"v1",...}`；`outbox_msgs` 表多一行 `pending` | 暂无 MQ，outbox 先堆积（M13 处理） | `git reset --hard m6.1; git clean -fd` |
| M6.3 | 作者作品列表 + 视频详情（无缓存版） | `video_service.go`、`video_handler.go`、`router.go` | `api /video/listByAuthorID @{author_id=<id>}`；`api /video/getDetail @{id=<vid>}` | 返回刚发布的视频 | — | `git reset --hard m6.2; git clean -fd` |
| **M7.1** | **Feed 最新流 + 软鉴权 → 最小闭环完成** | `feed\entity.go`、`feed\repo.go`、`feed\service.go`、`feed\handler.go`（路由与 SoftJWTAuth 在下一行一起加） | 见 M7.2 | — | 先不算 `is_liked`（固定 false），M9 补上 | `git reset --hard m6.3; git clean -fd` |
| M7.2 | 挂路由 + 软鉴权中间件 | `middleware\jwt\jwt.go`、`http\router.go` | 不带 token 与带 token 各调一次 `api /feed/listLatest @{limit=5}` | 都返回 `HTTP 200 {"video_list":[...],"next_time":..,"has_more":..}`；带错误 token 返回 401 | 游标是毫秒时间戳 | `git reset --hard m7.1; git clean -fd` |
| M8.1 | Redis 封装 + 降级启动 | `middleware\redis\redis.go`、`cache.go`、`cmd\main.go` | `go run ./cmd`；再 `docker stop feedsystem_video_go-redis-1` 后重启服务 | `Redis connected (cache enabled)`；停掉后 `Redis not available (cache disabled)` 但服务照常运行 | 记得 `docker start` 恢复 redis | `git reset --hard m7.2; git clean -fd` |
| M8.2 | token 缓存（登录写缓存、中间件先查缓存） | `account\service.go`、`middleware\jwt\jwt.go`、`http\router.go` | 登录后 `docker exec feedsystem_video_go-redis-1 redis-cli -a 123456 GET v1:account:<id>` | 输出与 `$T` 相同的 token | key 前缀是 `v1:` | `git reset --hard m8.1; git clean -fd` |
| M8.3 | 限流中间件 + 移植原项目 redis 测试 | `middleware\redis\redis.go`（`IncrementWithExpire`）、`redis_test.go`、`middleware\ratelimit\ratelimit.go`、`router.go` | `go test ./internal/middleware/redis -v`；连续登录 11 次 | `PASS`；第 11 次 `HTTP 429 {"error":"too many requests"}` | 额度共享（R12） | `git reset --hard m8.2; git clean -fd` |
| M8.4 | 视频详情缓存 + Feed 时间线缓存 | `video\video_service.go`、`video\popularity_cache.go`、`feed\service.go` | 调两次 getDetail，查 redis key | 第二次命中缓存，Redis 中能看到对应 key | 缓存与数据库不一致 | `git reset --hard m8.3; git clean -fd` |
| M9.1–M9.3 | 点赞：实体/仓储 → like/unlike（同步落库降级路径）→ isLiked/已赞列表 + Feed 的 `is_liked` | `video\like_*.go`、`router.go`、`feed\service.go` | `api /like/like @{video_id=<vid>} $T` 两次；`api /like/isLiked ...` | `HTTP 200`；第二次报 `user has liked this video`；`likes_count` +1 | 计数并发一致性 | 回到上一个 tag |
| M10.1–M10.4 | 评论（发布/删除/列表/@提及）与关注（关注/取关/粉丝/关注数）、用户主页 `getProfile` | `video\comment_*.go`、`social\*.go`、`router.go` | 评论发布后 listAll 能看到；关注后 getCounts 计数 +1 | 计数正确 | 不能关注自己 | 回到上一个 tag |
| M11.1–M11.4 | Feed 其余：点赞榜（复合游标）、关注流、话题流（#tag 提取）、热度榜（快照分页） | `feed\*.go`、`video\tag_entity.go`、`video_service.go` | 各接口返回顺序符合预期 | 分页无重复无遗漏 | 游标逻辑最难，会单独讲解 | 回到上一个 tag |
| M12.1–M12.3 | 上传：普通上传 + `/static` 静态访问 + 头像上传 → 分片上传/断点续传 + **移植原项目 `chunk_handler_test.go`** | `video\video_handler.go`、`video\chunk_*.go`、`account\handler.go`、`router.go` | `go test ./internal/video -v`；上传后浏览器打开返回的 URL | 6 个分片测试 `PASS`；文件可访问 | Windows 路径分隔符 | 回到上一个 tag |
| M13.1–M13.6 | RabbitMQ：连接与 DLX → 点赞/评论/关注事件发布 → `cmd\worker` 消费落库 → 热度 worker → outbox 轮询 + timeline 消费 | `middleware\rabbitmq\*.go`、`internal\worker\*.go`、`cmd\worker\main.go` | RabbitMQ 管理台 http://localhost:15672 能看到交换机/队列；点赞后由 worker 落库 | 日志 `LikeWorker started, consuming` | **必须停掉原项目 worker**（R4） | 回到上一个 tag |
| M14.1–M14.3 | 通知表 + SSE 推送 + 未读计数；私信 | `worker\ssehub.go`、`worker\notificationworker.go`、`message\*.go`、`router.go` | `curl.exe -N "http://localhost:8080/notification/stream?token=$T"` 保持连接，另一用户点赞 | 终端实时出现一条通知事件 | SSE 连接会一直挂着，用 Ctrl+C 结束 | 回到上一个 tag |
| M15.1–M15.3 | pprof → Dockerfile（api/worker 两个 target）→ 复刻版 docker-compose | `observability\pprof.go`（+移植测试）、`backend\Dockerfile`、`docker-compose.yml`、`configs\config.docker.yaml` | `docker compose up -d --build`；`docker compose ps` | 复刻版容器全部 healthy | 与原项目 compose **项目名/卷名冲突** → 复刻版用 `-p feed_video` | `docker compose -p feed_video down` + 回到上一个 tag |
| M16.1–M16.2 | 前端：复制原项目 `frontend\` → `npm ci; npm run dev` 对接复刻后端 → 完整点一遍 | `frontend\`（整体复制，不手敲） | 浏览器 http://localhost:5173 注册、发视频、刷 Feed、点赞、评论、关注、收通知 | 所有页面可用，无 4xx/5xx | 接口字段名不一致会导致页面空白 → 用浏览器 F12 看 Network | 删除 `frontend\` + 回到上一个 tag |
| M17.1 | CI：GitHub Actions（可选，推送 GitHub 时才生效） | `.github\workflows\ci.yml` | 本地模拟：`go vet ./...; go test -count=1 ./...; npm run build` | 全部通过 | 本地无法测 `-race` | 回到上一个 tag |

---

## 附录 A：切换开关（每次跑复刻版前后都要用）

```powershell
# 切换到复刻模式：停掉原项目的 API / Worker / 前端，保留 MySQL / Redis / RabbitMQ 给复刻版用
docker compose -f "D:\Golang项目\feedsystem_video_go\docker-compose.yml" stop backend worker frontend

# 切回原项目
docker compose -f "D:\Golang项目\feedsystem_video_go\docker-compose.yml" start backend worker frontend
```

## 附录 B：`api` 辅助函数（M0.4 粘贴进终端用；M1.1 保存为 `scripts\api.ps1`）

作用：用一行命令发送 JSON 请求，**无论成功失败都打印 `HTTP 状态码 + 返回内容`**，成功时把解析后的结果放进 `$LAST`（例如 `$LAST.token`）。

```powershell
function api {
  param([string]$Path, [hashtable]$Body = @{}, [string]$Token = "")
  $headers = @{}
  if ($Token) { $headers["Authorization"] = "Bearer $Token" }
  $bytes = [Text.Encoding]::UTF8.GetBytes((ConvertTo-Json $Body -Compress))
  try {
    $r = Invoke-WebRequest -UseBasicParsing -Method Post -Uri "http://localhost:8080$Path" `
         -ContentType "application/json; charset=utf-8" -Headers $headers -Body $bytes
    $global:LAST = $r.Content | ConvertFrom-Json
    "HTTP $($r.StatusCode) $($r.Content)"
  } catch {
    $resp = $_.Exception.Response
    if ($resp) {
      $reader = New-Object IO.StreamReader($resp.GetResponseStream())
      "HTTP $([int]$resp.StatusCode) $($reader.ReadToEnd())"
    } else { "ERROR $($_.Exception.Message)" }
  }
}
```

使用：`. .\scripts\api.ps1`（注意开头的点和空格，表示"加载到当前终端"）。

## 附录 C：通用失败排查

| 现象 | 原因 | 解决 |
|---|---|---|
| `go: command not found` / `'go' 不是内部或外部命令` | 新开的终端没有 PATH | 重开终端；`go version` 验证 |
| `missing go.sum entry` | 依赖没下载 | 在 backend 下 `go mod tidy` |
| `undefined: xxx` | 手敲拼写错 / 大小写错（Go 里首字母大写才能被别的包使用） | 对照我给的代码逐字检查 |
| `imported and not used` | 导入了包没用 | 删掉那行 import |
| `bind: Only one usage of each socket address` | 8080 被占 | 附录 A 切换到复刻模式；或关掉另一个 `go run` 窗口 |
| `Access denied for user 'root'` | 连到了本地 3306 | 检查 `configs\config.yaml` 端口是 3307，且在 backend 目录运行 |
| 返回 `ERROR Unable to connect to the remote server` | 服务没启动 / 已崩溃 | 看 `go run` 那个窗口的最后几行日志 |
| 返回 `HTTP 401 invalid or expired token` | token 过期（15 分钟） | 重新登录拿 `$T` |
| 中文变成乱码 | 文件不是 UTF-8 | VS Code 右下角切换为 UTF-8 后重新保存 |

## 验证方式总结

- **每个增量**：`gofmt -l .`、`go build ./...`、`go vet ./...` 无输出 + 表中验收命令输出与预期一致 → 才提交并打 tag。
- **从 M4.4 起**：每个增量额外跑一次 `go test -count=1 ./...` 和 `scripts\smoke.ps1`，确保旧功能没被弄坏。
- **最终验收**（M16）：复刻版后端 + 原前端，在浏览器里完整走通所有功能。
