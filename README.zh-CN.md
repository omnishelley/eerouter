<h1 align="center">eeRouter</h1>

<p align="center">
  <strong>easy enterprise AI Router</strong><br />
  可自托管、开源的 AI 路由网关与管理控制台，兼容 OpenAI 与 Anthropic 协议。
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-green.svg" alt="MIT License" /></a>
  <img src="https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white" alt="Go 1.22+" />
  <img src="https://img.shields.io/badge/Vue-3-42b883?logo=vue.js&logoColor=white" alt="Vue 3" />
  <img src="https://img.shields.io/badge/MySQL-8-4479A1?logo=mysql&logoColor=white" alt="MySQL 8" />
  <img src="https://img.shields.io/badge/Redis-4+-DC382D?logo=redis&logoColor=white" alt="Redis 4+" />
</p>

<p align="center">
  <a href="README.md">English</a> ·
  <strong>简体中文</strong> ·
  <a href="README.fr.md">Français</a> ·
  <a href="README.ru.md">Русский</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.ar.md">العربية</a> ·
  <a href="README.ja.md">日本語</a> ·
  <a href="README.ko.md">한국어</a>
</p>

<p align="center">
  <a href="#什么是-eerouter">项目简介</a> ·
  <a href="#核心功能">核心功能</a> ·
  <a href="#使用场景">使用场景</a> ·
  <a href="#快速开始">快速开始</a> ·
  <a href="#配置说明configyaml">配置说明</a> ·
  <a href="#api-摘要">API</a> ·
  <a href="#参与贡献">贡献</a>
</p>

---

## 什么是 eeRouter

eeRouter 是一个可自托管的企业级 AI 路由网关与管理控制台，能力参考 OpenRouter / LiteLLM，但使用 **Go 1.22 后端 + Vue 3 (TypeScript) 前端** 重新设计与实现。

它把「虚拟账户 + 虚拟模型」与「真实账户 + 真实模型」解耦：

- 客户端只持有 eeRouter 签发的虚拟 API Key（`ee-...`）、统一的 BaseURL 与虚拟模型 ID；
- eeRouter 按路由策略与自定义规则把请求转发给真实模型，上游异常时自动故障转移，并记录用量、请求内容与返回结果；
- 真实账户的 API Key 仅保存在服务端，永远不会出现在管理 API 响应和前端页面中。

```
客户端  →  {BaseURL}/v1/chat/completions  |  {BaseURL}/v1/messages
              │
              ▼
        eeRouter 网关
        ├── 虚拟账户 / 虚拟模型定位
        ├── 规则引擎 + 路由策略（优先级 / 加权随机 / 轮询 / 最低延迟）
        ├── 故障转移 + 冷却
        ├── 协议请求头替换、用量提取、SSE 透传
        └── 用量记录 + 请求/响应捕获（standard：Redis → MySQL；lite：写入本地 SQLite，无缓存记录）
              │
              ▼
        真实账户（OpenAI BaseURL / Anthropic BaseURL）
```

**技术栈**

| 层级 | 技术 |
| --- | --- |
| 后端 | Go 1.22，标准库 `net/http`，无 Web 框架；支持 standard（MySQL + Redis）与 lite（SQLite，无 Redis）两种运行模式 |
| 前端 | Vue 3 + TypeScript + Vite（自研设计系统，无重型 UI 框架） |
| 存储 | standard：MySQL 8（业务数据、用量、已落库缓存）+ Redis 4+（会话、路由运行时状态、待落库缓存队列）；lite：本地 SQLite 文件（业务数据、用量；会话与路由运行时状态存于进程内存），无缓存记录 |
| 部署 | 单二进制同时托管 API 与 SPA，或使用 Docker Compose |

---

## 为什么选择 eeRouter

跨供应商、跨团队管理大模型调用很快就变得复杂：接口格式不同、密钥散落在各处、没有故障转移，也看不到请求内容和花费。eeRouter 用一个轻量、可自托管的服务解决这些问题：

- **一个网关，两种协议** —— 客户端可用 OpenAI Chat Completions 或 Anthropic Messages 调用，网关按原协议转发到对应上游。
- **虚拟化接入** —— 为每个团队或应用签发独立的虚拟账户与 Key，无需共享真实上游密钥。
- **智能路由** —— 支持优先级、加权随机、轮询、最低延迟以及安全的表达式自定义规则。
- **自动故障转移** —— 上游报错或限流时按候选顺序切换到下一个映射，并让异常映射短暂冷却。
- **完整可观测性** —— 每次调用写入用量记录，提供总览与四维度统计；standard 模式还可按条件捕获请求/响应原文。
- **多语言控制台与后端消息** —— 支持 English（默认）、简体中文、Français、Русский、Español、العربية（RTL）、日本語、한국어。可在登录页和操作页切换界面语言；后端 API 消息按 `Accept-Language` 自动本地化，默认及兜底为英文。
- **轻量部署** —— Go 标准库后端、单个静态二进制，只需 MySQL 与 Redis；也可选择 lite 简易模式，仅需一个本地 SQLite 文件，无需任何外部服务。

---

## 核心功能

### 1. 实体与路由

| 实体 | 说明 | 关键字段 |
| --- | --- | --- |
| 虚拟账户 | 客户端的调用入口，归属于一个使用方/团队 | 账户名、API Key（`ee-` + 32 位随机字母数字）、描述、启用状态 |
| 虚拟模型 | 归属于某个虚拟账户，是客户端请求里的 `model` | 模型 ID、上下文窗口（默认 1,000,000）、最大输出 Token（默认 128,000）、路由模式/策略/规则 |
| 真实账户 | 上游大模型的访问凭据 | 账户名、API Key、OpenAI BaseURL 与格式开关、Anthropic BaseURL 与格式开关 |
| 真实模型 | 真实账户下可调用的上游模型 | 真实模型 ID、上下文窗口、最大输出 Token |
| 映射 | 虚拟模型 ↔ 真实模型（多对多） | 优先级（越小越优先）、权重、启用状态 |

**接口格式与 BaseURL 对应关系**

| 客户端协议 | 虚拟统一 BaseURL | 实际追加路径 | 上游使用的真实账户字段 |
| --- | --- | --- | --- |
| OpenAI Chat Completions | `{public_base_url}/v1` | `/chat/completions` | `openai_base_url` + `/chat/completions` |
| Anthropic Messages | `{public_base_url}` | `/v1/messages` | `anthropic_base_url` + `/v1/messages`（若地址已以 `/v1` 结尾，则只追加 `/messages`） |

- 两种虚拟 BaseURL 由 `server.public_base_url` 统一生成，对所有虚拟账户相同且不落库；设为 `auto` 时按访问的主机名自动生成。
- OpenAI 鉴权支持 `Authorization: Bearer ee-xxx`（也兼容 `x-api-key`）；Anthropic 支持 `x-api-key: ee-xxx`（也兼容 Bearer）。`GET /v1/models` 返回该虚拟账户下已启用的虚拟模型。
- 转发时网关会：替换 `model` 为真实模型 ID；替换鉴权头为真实账户 Key；保留其余参数与请求头；OpenAI 流式请求自动附加 `stream_options.include_usage=true`；SSE 响应逐块透传并立即 flush。

### 2. 路由策略、自定义规则与故障转移

每个虚拟模型有一个 `routing_mode`：

- `preset`（固定策略）：对全部「启用且支持当前协议」的映射应用一种策略；
- `rules`（自定义规则）：先按顺序判断规则条件，**第一条成立的规则生效**。规则选中的目标按选择顺序优先尝试；`rule_fallback=true` 时再按默认排序策略追加其余可用映射，`false` 时只尝试规则目标。没有规则命中时使用全部可用映射。

四种固定策略：

| 策略 | 行为 |
| --- | --- |
| `priority` 优先级故障转移 | 按映射优先级升序（相同则按映射 ID）尝试 |
| `weighted` 加权随机 | 按权重不放回随机排序作为尝试顺序 |
| `round_robin` 轮询 | 以虚拟模型为单位在 Redis 中维护游标 |
| `least_latency` 最低延迟 | 优先近期平均延迟最低的映射；尚未测量的映射先被探测（Redis EWMA，1 小时过期） |

**自定义规则表达式（安全解析，不使用 eval）**

- 变量：`tokens`、`max_output_tokens`、`stream`、`has_tools`、`has_images`、`message_count`、`protocol`（`openai` / `anthropic`）、`user`、`model`
- 函数：`header("x-name")`、`contains(a, b)`、`startsWith(a, b)`、`lower(a)`、`len(a)`
- 运算：`and`/`or`/`not`（也支持 `&&`/`||`/`!`）、`==` `!=` `>` `>=` `<` `<=`、中缀 `contains` / `startsWith`
- 示例：`tokens > 128000`、`tokens > 100000 and has_tools`、`protocol == "anthropic"`、`header("x-route") == "fast"`、`user contains "vip"`

虚拟模型详情页提供**路由预览**，可模拟协议、tokens、stream、工具调用、图片、请求头等上下文，查看命中的规则与实际候选顺序（不会发起真实调用，也不会推进轮询游标）。

**故障转移**

- 遇到网络/连接错误、读取响应失败，或上游返回 `401` `403` `404` `408` `409` `425` `429` 及 `5xx` 时，继续尝试下一个候选，并让该映射进入冷却（`gateway.cooldown_seconds`，默认 30 秒）。
- 冷却中的映射优先跳过；若所有候选都在冷却，仍按原顺序全部尝试。
- `400` `413` `415` `422` 等请求错误不做故障转移，直接把上游响应原样返回。
- 非流式请求在写出响应前可完整故障转移；流式请求在收到上游 2xx 并开始写响应头之后不再切换。
- 所有候选都失败时：优先返回最后一个上游错误响应；若全部是网络错误，返回协议对应的 502 错误结构。

### 3. 请求/响应缓存（留痕归档，仅 standard 模式）

> 这里的「缓存」是请求与响应内容的捕获归档：用于审计、回放查看与问题排查，不会把缓存结果作为模型回复直接返回。
>
> lite 简易模式不提供缓存记录功能：管理端隐藏「缓存记录」入口，`/api/cache/*` 接口返回 404。

```
命中过滤条件 → 写入 Redis 队列（SET EX + ZSET 索引）→ 定时/手动批量落库 MySQL → 超过保留期限自动清理
```

- Redis key（带 `redis.key_prefix`）：`cache:item:{id}`、`cache:index`。
- 后台任务按 `flush_interval_seconds`（默认 30 秒）把队列按 `batch_size` 分批写入 MySQL；使用 `INSERT IGNORE`，成功后才从 Redis 删除，崩溃不丢数据也不重复。
- 「缓存记录」页合并展示未落库的 Redis 记录与已落库的 MySQL 记录（未落库优先）；「立即落库」可手动触发。
- 捕获设置：总开关、是否缓存请求体/响应体、是否仅缓存成功请求；虚拟账户/虚拟模型筛选、内容关键词、总 Token 数上下限；`ttl_seconds`、`retention_days`、`flush_interval_seconds`、`batch_size`、`max_body_bytes`、`queue_max_items`。
- 捕获失败只记录警告日志，不影响正常代理与用量统计。

### 4. 用量统计

- 每次到达虚拟模型的有效调用（成功或最终失败）都会写入一条 `usage_records`。
- Token 获取：OpenAI 读取 `usage.prompt_tokens / completion_tokens`（流式读取最后带 `usage` 的 chunk）；Anthropic 读取 `usage.input_tokens / output_tokens` 并把缓存 Token 计入输入；上游未返回时使用内置启发式估算。
- **总览**：KPI（含环比）、每日 Token 趋势（图表/表格）、协议分布、TOP 5、最近请求；无流量时展示三步接入引导。
- **用量统计**：按虚拟账户、虚拟模型、真实账户、真实模型四个维度、任意日期范围与关键词统计，并给出合计行与 Token 占比；支持按「全部记录」或指定维度对象清理某日期之前的用量记录（先预览匹配条数，再二次确认永久删除，不影响账户与模型配置）。
- 按天聚合使用 `server.stats_utc_offset_hours`（默认 +8）。

### 5. 管理端页面

| 页面 | 能力 |
| --- | --- |
| 登录 | 管理员账号登录，会话 Cookie（HttpOnly）；standard 模式会话存于 Redis，lite 模式存于进程内存；支持切换界面语言 |
| 总览 | KPI、Token 趋势、协议分布、Top 5、最近请求、三步接入引导 |
| 虚拟账户 | 统一 BaseURL 展示与复制、搜索、新建/编辑、生成/轮换 API Key、显隐与复制、启停、删除 |
| 虚拟模型 | 搜索/按账户筛选、新建/编辑/启停/删除，进入路由配置页 |
| 虚拟模型配置 | 路由模式、四种策略、规则编辑与条件预设、有序目标选择、回退开关、映射增删改、路由预览、未保存离开确认 |
| 真实账户 | 新建/编辑/启停/删除；分别配置 OpenAI 与 Anthropic 格式、BaseURL 及最终请求地址预览 |
| 真实模型 | 搜索/按账户筛选、新建/编辑/启停/删除；上下文与最大输出默认值与快捷预设 |
| 缓存记录 | 捕获状态与队列概况、筛选、明细分页、详情抽屉（JSON 自动格式化、SSE 原文）、「立即落库」、捕获设置（仅 standard 模式显示） |
| 用量统计 | 四维度切换、快捷/自定义日期范围、关键词、汇总行与 Token 占比条 |
| 系统信息 | 统一 BaseURL、运行状态（standard 显示 MySQL/Redis，lite 显示 SQLite）、配置说明、转发规则、OpenAI/Anthropic curl 示例 |

界面支持响应式布局、键盘焦点样式、`prefers-reduced-motion`；所有语言均保持从左到右的界面布局，阿拉伯语文本按正确的双向文本规则显示。

**界面语言**：English（默认）、简体中文、Français、Русский、Español、العربية、日本語、한국어。可在登录页或控制台侧边栏/移动端顶部的语言选择器中切换，选择结果保存在浏览器 `localStorage`。前端请求会携带 `Accept-Language`，因此后端校验与 API 错误消息也会按当前语言返回（未翻译的消息回退英文）。

### 安全策略

- 真实账户 API Key 仅保存在服务端，管理 API 不会返回，前端页面也不会展示。
- 管理员会话 Cookie 使用 `HttpOnly`、`SameSite=Lax`，在 HTTPS / 可信代理请求头下启用 `Secure`。
- 自定义规则表达式由专用解析器解析，不进行任何动态代码求值。
- 虚拟 API Key 基于密码学随机数生成（`ee-` + 32 位字母数字），可随时轮换，旧 Key 立即失效。

---

## 使用场景

- **多供应商路由**：对应用只暴露一个 OpenAI/Anthropic 兼容入口，背后按模型或规则路由到不同上游。
- **团队/租户隔离**：为每个团队或应用分配独立虚拟账户与 Key，随时吊销或轮换，无需接触真实上游凭据。
- **成本与可靠性控制**：默认走更便宜或更快的模型，失败时回退到高可用模型；长上下文或工具调用走专用模型。
- **高可用故障转移**：配置多个真实账户/映射，结合优先级或加权策略抵御上游限流与故障。
- **审计与排障**：按条件（如仅失败请求、指定账户、关键词）捕获请求/响应原文并在控制台查看。
- **用量可视化**：无需自建计费/日志管道，即可按团队、模型、上游查看请求数、Token、成功率与延迟。
- **平滑迁移**：按规则或优先级逐步从一个供应商/模型迁移到另一个，客户端代码保持不变。

---

## 快速开始

### 方式 0 —— 下载即用（推荐快速体验）

无需安装 Go、Node.js、MySQL 或 Redis：下载对应平台的可执行包，解压后运行启动脚本即可。首次启动会进入配置向导（默认 lite 模式，使用本地 SQLite 文件），完成后自动打开浏览器。

**Linux / macOS 一键安装：**

```bash
curl -fsSL https://raw.githubusercontent.com/omnishelley/eerouter/main/scripts/install.sh | sh
cd ~/.local/share/eerouter && ./start.sh
```

**手动下载**：前往 [GitHub Releases](https://github.com/omnishelley/eerouter/releases/latest) 下载 `eerouter-<版本>-<系统>-<架构>.tar.gz`（Linux/macOS）或 `.zip`（Windows）：

- **Linux / macOS**：解压后运行 `./start.sh`（若提示权限不足，先执行 `chmod +x start.sh eerouter`）。
- **Windows**：解压后双击 `start.bat`。
- **macOS 提示“无法验证开发者”**：执行 `xattr -d com.apple.quarantine ./eerouter` 后重试（通过上面的安装脚本下载不会触发该限制）。

> lite 模式不提供请求/响应缓存记录，且仅支持单实例；生产部署请使用下方的 Docker Compose（standard 模式）或预构建镜像 `ghcr.io/omnishelley/eerouter:latest`。发布包校验值见 Release 中的 `checksums.txt`。

### 方式 A —— Docker Compose（推荐）

前置条件：Docker 与 Docker Compose v2。

```bash
git clone https://github.com/omnishelley/eerouter.git
cd eerouter
docker compose up -d --build
```

该命令会启动 MySQL 8、Redis 7 与 eeRouter，访问 <http://localhost:8011>。

默认管理员账号：`admin` / `eerouter123`（非本地部署请修改 `docker-compose.yml` 中的 `EEROUTER_ADMIN_PASSWORD`）。

### 方式 B —— 源码运行

前置条件：

- Go 1.22+
- Node.js 20+（含 npm）
- MySQL 8 与 Redis 4+（仅 standard 模式需要；lite 模式只需本地 SQLite 文件，无需额外依赖）

1. 准备配置文件。可以直接启动，若当前目录没有 `config.yaml`，程序会在交互式终端中自动进入**命令行配置向导**，依次询问运行模式（standard/lite，默认 lite）、服务监听地址、管理员账号，以及对应模式的数据库连接信息（MySQL 与 Redis，或 SQLite 文件路径），生成 `config.yaml` 后继续启动。也可以手动复制 `config.example.yaml` 为 `config.yaml` 并编辑，或设置 `EEROUTER_*` 环境变量覆盖（`config.yaml` 含敏感凭据，已加入 `.gitignore`，不会提交）。手动配置示例：

```yaml
server:
  listen: ":8011"
  public_base_url: "auto"     # 生产环境建议改为固定地址，如 https://router.example.com
  dist_dir: "./web/dist"
admin:
  username: "admin"
  password: "eerouter123"     # 请修改
mysql:
  host: "127.0.0.1"
  port: 3306
  user: "root"
  password: "123456"
  database: "eerouter"
redis:
  host: "127.0.0.1"
  port: 6379
  password: ""
  key_prefix: "eerouter:"
```

首次启动会自动创建 `eerouter` 数据库与全部表结构。

2. 安装依赖、构建并运行：

```bash
make deps      # go mod download + npm install
make build     # 构建 web/dist 并内嵌进 backend/bin/eerouter
make release   # 交叉编译各平台并打包到 dist/（VERSION=v0.1.0 可指定版本号）
make run       # 启动服务（:8011）
```

或分步执行：

```bash
cd web && npm install && npm run build && cd ..
make sync-web-dist
cd backend && go build -tags webdist -o bin/eerouter ./cmd/eerouter && cd ..
./backend/bin/eerouter -config config.yaml
# 加 -open 可在启动后自动打开浏览器；-version 可查看版本号
# 或使用 nohup 后台运行：nohup ./backend/bin/eerouter -config config.yaml > eerouter.log 2>&1 & echo $! > eerouter.pid
```

启动后访问 <http://localhost:8011>，使用 `config.yaml` 中 `admin` 节点的账号密码登录。

**开发模式**（前端热更新）：

```bash
# 终端 1：后端（:8011）
make dev-backend
# 终端 2：Vite（:5173，/api 与 /v1 代理到 127.0.0.1:8011）
make dev-web
```

---

### 方式 C —— 简易版（lite 模式：SQLite，无 Redis）

不需要 MySQL 与 Redis，适合单机轻量部署：

- 使用本地 SQLite 文件（WAL 模式），首次启动自动建表；
- 缓存记录功能整体不可用（管理端会隐藏入口，`/api/cache/*` 返回 404）；
- 管理员会话与路由运行态（轮询游标、延迟 EWMA、冷却）保存在进程内存，重启后重置，不支持多实例共享；
- 其余路由、故障转移、用量统计与管理功能与标准版一致。

在 `config.yaml` 中设置（或设置环境变量 `EEROUTER_MODE=lite`、`EEROUTER_SQLITE_PATH=./eerouter.db`）：

```yaml
mode: "lite"
sqlite:
  path: "./eerouter.db"
admin:
  username: "admin"
  password: "eerouter123"     # 请修改
```

配置向导在检测到缺少 `config.yaml` 时也会询问运行模式，选择 `lite` 即可跳过 MySQL/Redis 配置。

## 第一次路由（约 3 分钟）

1. **真实账户 → 新建**：填写上游 API Key、OpenAI BaseURL（通常以 `/v1` 结尾）和/或 Anthropic BaseURL（服务根地址），打开对应格式开关。
2. **真实模型 → 新建**：选择真实账户，填写上游模型 ID（如 `gpt-4.1`、`claude-sonnet-4-5`），设置上下文窗口与最大输出 Token（默认 1,000,000 / 128,000）。
3. **虚拟账户 → 新建**：系统自动生成 `ee-` 开头的 API Key。
4. **虚拟模型 → 新建**：选择虚拟账户，填写客户端使用的模型 ID（如 `smart-chat`）；创建后自动进入路由配置页。
5. 在路由配置页**添加映射**（可多选真实模型）、调整优先级/权重、选择策略或编写规则，可先在右侧「路由预览」验证候选顺序。
6. 客户端调用：

```bash
# OpenAI 格式（BaseURL = http://localhost:8011/v1）
curl http://localhost:8011/v1/chat/completions \
  -H "Authorization: Bearer ee-你的虚拟Key" \
  -H "Content-Type: application/json" \
  -d '{"model":"smart-chat","messages":[{"role":"user","content":"你好"}]}'

# Anthropic 格式（BaseURL = http://localhost:8011）
curl http://localhost:8011/v1/messages \
  -H "x-api-key: ee-你的虚拟Key" \
  -H "anthropic-version: 2023-06-01" \
  -H "Content-Type: application/json" \
  -d '{"model":"smart-chat","max_tokens":1024,"messages":[{"role":"user","content":"你好"}]}'
```

使用 SDK：

```python
# OpenAI SDK
from openai import OpenAI

client = OpenAI(base_url="http://localhost:8011/v1", api_key="ee-你的虚拟Key")
resp = client.chat.completions.create(
    model="smart-chat",
    messages=[{"role": "user", "content": "你好"}],
)
print(resp.choices[0].message.content)
```

```python
# Anthropic SDK
import anthropic

client = anthropic.Anthropic(base_url="http://localhost:8011", api_key="ee-你的虚拟Key")
msg = client.messages.create(
    model="smart-chat",
    max_tokens=1024,
    messages=[{"role": "user", "content": "你好"}],
)
print(msg.content[0].text)
```

---

## 配置说明（config.yaml）

所有配置集中在本文件，环境变量（`EEROUTER_*`）可覆盖文件值。修改后重启后端生效。

| 配置项 | 默认值 | 说明 |
| --- | --- | --- |
| `mode` | `standard` | 运行模式：`standard` 使用 MySQL + Redis 并支持缓存记录；`lite` 使用 SQLite 本地文件，无 Redis、无缓存记录 |
| `sqlite.path` | `./eerouter.db` | lite 模式的 SQLite 文件路径（目录不存在时自动创建） |
| `server.listen` | `:8011` | 管理端与网关监听地址 |
| `server.public_base_url` | `auto` | 组装虚拟 BaseURL；`auto` 取请求 Host；生产环境建议设固定 URL |
| `server.dist_dir` | `./web/dist` | 前端构建产物目录（相对启动目录） |
| `server.stats_utc_offset_hours` | `8` | 统计按天聚合的时区偏移 |
| `server.trust_proxy_headers` | `false` | 是否信任反向代理的 `X-Forwarded-Proto/Host` |
| `admin.username` / `admin.password` | 用户名 `admin`（密码来自配置文件；Docker Compose 中为 `eerouter123`） | 管理端登录凭据（单管理员） |
| `admin.session_ttl_hours` | `24` | 登录会话有效期 |
| `mysql.host/port/user/password/database` | 端口 `3306`、库名 `eerouter`（主机/用户/密码来自配置文件） | MySQL 连接；首次启动自动建库（仅 standard 模式使用） |
| `mysql.max_open_conns/max_idle_conns/conn_max_lifetime_minutes` | `50` / `10` / `30` | 连接池设置（仅 standard 模式使用） |
| `redis.host/port/password/db` | 端口 `6379`、DB `0`（主机/密码来自配置文件） | Redis 连接（仅 standard 模式使用） |
| `gateway.response_header_timeout_seconds` | `120` | 等待上游响应头的超时（流式首包同样受约束） |
| `gateway.upstream_timeout_seconds` | `600` | 非流式请求总超时 |
| `gateway.cooldown_seconds` | `30` | 映射失败后的冷却时间 |
| `gateway.max_request_body_bytes` | `20971520` | 客户端请求体上限（20 MB） |
| `gateway.max_upstream_error_bytes` | `1048576` | 读取上游错误体的上限 |
| `gateway.latency_ewma_alpha` | `0.3` | 延迟 EWMA 平滑系数 |
| `gateway.default_anthropic_version` | `2023-06-01` | 客户端未传 `anthropic-version` 时的默认值 |

支持的环境变量：`EEROUTER_MODE`、`EEROUTER_SQLITE_PATH`、`EEROUTER_LISTEN`、`EEROUTER_PUBLIC_BASE_URL`、`EEROUTER_ADMIN_USERNAME`、`EEROUTER_ADMIN_PASSWORD`、`EEROUTER_MYSQL_HOST/PORT/USER/PASSWORD/DATABASE`、`EEROUTER_REDIS_HOST/PORT/PASSWORD/DB/KEY_PREFIX`。配置文件路径本身也可通过 `EEROUTER_CONFIG`（或 `-config`）指定。

**MySQL 表（standard 模式）**：`virtual_accounts`、`virtual_models`、`virtual_model_targets`、`real_accounts`、`real_models`、`usage_records`、`cache_records`、`settings`。

**SQLite 表（lite 模式）**：与 MySQL 相同，但不包含 `cache_records`；首次启动自动创建。

**Redis 键（standard 模式，均带前缀）**：`session:{token}`、`rr:{虚拟模型ID}`、`latency:{映射ID}`、`cooldown:{映射ID}`、`cache:item:{记录ID}`、`cache:index`。lite 模式下会话与路由运行态（轮询游标、延迟 EWMA、冷却）保存在进程内存中。

**生产部署建议**：修改默认管理员密码；通过 HTTPS 反向代理访问；配置固定的 `server.public_base_url`（或开启 `trust_proxy_headers`）；standard 模式使用独立的 MySQL 用户与带密码的 Redis；lite 模式建议为 SQLite 文件所在目录配置持久化存储与备份，并仅部署单个实例。

---

## API 摘要

### 网关接口

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| `POST` | `/v1/chat/completions` | OpenAI Chat Completions；`Authorization: Bearer ee-...`（也支持 `x-api-key`） |
| `POST` | `/v1/messages` | Anthropic Messages；`x-api-key: ee-...`（也支持 Bearer） |
| `GET` | `/v1/models` | 返回该虚拟账户下已启用的虚拟模型 |

### 管理 API

除 `/api/auth/login` 与 `/api/health` 外均需登录会话 Cookie。错误统一为 `{"error":{"code":"...","message":"..."}}`。

| 方法与路径 | 说明 |
| --- | --- |
| `POST /api/auth/login` / `POST /api/auth/logout` / `GET /api/auth/me` | 登录、退出、当前用户 |
| `GET /api/health` / `GET /api/system/info` | 健康检查（公开）/ 系统与接入信息；返回 `mode`（`standard`/`lite`）及对应依赖状态 |
| `GET /api/virtual-accounts/generate-key` | 生成唯一 `ee-` Key |
| `GET/POST /api/virtual-accounts`、`GET/PUT/DELETE /api/virtual-accounts/{id}`、`POST .../rotate-key` | 虚拟账户管理 |
| `GET/POST /api/real-accounts`、`GET/PUT/DELETE /api/real-accounts/{id}` | 真实账户管理 |
| `GET/POST /api/real-models`、`GET/PUT/DELETE /api/real-models/{id}` | 真实模型管理 |
| `GET/POST /api/virtual-models`、`GET/PUT/DELETE /api/virtual-models/{id}` | 虚拟模型与路由配置（详情返回 `{model, targets}`） |
| `POST /api/virtual-models/{id}/targets` | 批量添加映射 |
| `PUT/DELETE /api/targets/{id}` | 修改映射优先级/权重/启用状态、删除映射 |
| `POST /api/virtual-models/{id}/route-preview` | 预览候选顺序、命中规则与未参与映射 |
| `GET/PUT /api/cache/settings` | 读取/保存缓存捕获设置（仅 standard 模式；lite 返回 404） |
| `GET /api/cache/records`、`GET /api/cache/records/{id}`、`POST /api/cache/flush` | 缓存列表（合并 Redis/MySQL）、详情、手动落库（仅 standard 模式；lite 返回 404） |
| `GET /api/stats/overview?days=7` | 总览（汇总、环比、趋势、协议分布、Top 5、最近请求） |
| `GET /api/stats/usage?dimension=...&from=YYYY-MM-DD&to=YYYY-MM-DD&q=` | 四维度用量统计与合计 |
| `GET /api/stats/usage/entities?dimension=...` | 列出该维度下有用量记录的对象（清理目标选择） |
| `POST /api/stats/cleanup` | 清理指定日期之前的用量记录：`{before, dimension?, entity_id?, dry_run?}`；`dry_run=true` 仅返回匹配条数，`dimension` 留空表示全部记录 |

---

## 目录结构

```
.
├── config.yaml                  # 运行配置
├── Dockerfile / docker-compose.yml
├── Makefile
├── backend/
│   ├── cmd/eerouter/main.go     # 入口：依赖初始化、路由装配、优雅退出、SPA 托管
│   ├── internal/
│   │   ├── config/              # YAML 配置 + 环境变量覆盖 + 校验
│   │   ├── database/            # MySQL / SQLite 连接、自动建库、内嵌 schema
│   │   ├── domain/              # 实体模型与公共校验
│   │   ├── store/               # 所有数据读写（MySQL / SQLite 方言差异集中隔离）
│   │   ├── routing/             # 表达式解析器、路由引擎与策略
│   │   ├── gateway/             # /v1 代理：故障转移、流式透传、用量解析、Redis/内存路由运行态
│   │   ├── capture/             # 缓存设置、过滤、Redis 队列与定时落库（仅 standard 模式）
│   │   ├── api/                 # 管理端 REST API 与会话鉴权（Redis/内存会话存储）
│   │   ├── i18n/                # 后端 API 多语言消息（en/zh/fr/ru/es/ar/ja/ko）
│   │   ├── idgen/               # API Key / 请求 ID / UUID 生成
│   │   └── integration/         # 端到端集成测试
│   └── go.mod
└── web/
    └── src/
        ├── api/                 # 类型定义与请求封装
        ├── components/          # 弹窗、开关、复制、分页、趋势图、路由预览、语言切换等
        ├── composables/         # 登录状态、Toast、确认框
        ├── data/                # 供应商 API 预设
        ├── i18n/                # 多语言核心与 en/zh/fr/ru/es/ar/ja/ko 语言包
        ├── layouts/  pages/  router/  styles/  utils/
        └── vite.config.ts
```

---

## 多语言支持

控制台与后端 API 内置八种语言：

| 语言 | 代码 |
| --- | --- |
| English（默认） | `en` |
| 简体中文 | `zh` |
| Français | `fr` |
| Русский | `ru` |
| Español | `es` |
| العربية | `ar` |
| 日本語 | `ja` |
| 한국어 | `ko` |

- 可在**登录页**以及控制台**侧边栏 / 移动端顶部**的语言选择器中切换。
- 选择保存在浏览器 `localStorage`（`eerouter.locale`）；没有保存记录时默认英语。
- 阿拉伯语与英语保持一致从左到右的界面布局（侧边栏在左、内容左对齐、图标在文字前），阿拉伯文字本身按浏览器双向文本规则正确显示。
- **后端消息**：管理 API 与网关错误消息根据请求头 `Accept-Language`（或查询参数 `?lang=`）返回对应语言，支持 `en`、`zh`、`fr`、`ru`、`es`、`ar`、`ja`、`ko`；默认与兜底为英文。
- 新增界面语言：新建 `web/src/i18n/locales/<code>.ts`（与 `en.ts` 保持相同 key），在 `web/src/i18n/index.ts` 注册并加入 `localeOptions`；后端消息则在 `internal/i18n/messages_<code>.go` 增加语言包并注册到 `internal/i18n/i18n.go`。

---

## 测试

```bash
# 后端全部测试（端到端集成测试需要 config.yaml 中的 MySQL/Redis 可连接；lite 模式下无需外部服务）
cd backend && go test ./...

# 不依赖外部服务的单元测试（含 SQLite lite 存储测试）
cd backend && go test ./internal/config/ ./internal/routing/ ./internal/gateway/ ./internal/store/

# 前端类型检查与构建
cd web && npm run typecheck && npm run build
```

集成测试使用独立数据库 `eerouter_it` 与一次性 Redis key 前缀，不会触碰 `eerouter` 数据。测试覆盖：登录鉴权、实体 CRUD 与校验、映射与 Key 不泄露、路由预览与自定义规则、OpenAI 故障转移与冷却跳过、流式 SSE 透传与用量解析、Anthropic 非流式/流式、400 原样透传与失败统计、缓存设置/合并列表/详情/落库、四维度用量统计、Key 轮换、级联删除与规则清理、退出登录。

---

## 已知边界与说明

- 仅实现 **OpenAI Chat Completions** 与 **Anthropic Messages** 两类接口；未包含 Embeddings、Responses、Images、Files 等端点。
- 自定义规则中的 `tokens` 是基于字符的**估算输入 token**，并非精确分词结果；实际计费/统计的 Token 优先使用上游返回的 `usage`。
- 「缓存」为请求/响应留痕归档，不会用缓存内容直接应答模型请求。
- 单管理员账号来自配置文件，未实现多用户/RBAC；生产部署请修改默认密码并通过 HTTPS 反向代理访问。
- standard 模式下路由游标、延迟 EWMA 与冷却状态存放在 Redis，假设单个 Redis 实例，`least_latency` 会优先探测尚无延迟数据的映射；lite 模式下这些状态保存在进程内存，重启后重置，且不支持多实例共享。
- 缓存记录功能仅 standard 模式提供，lite 模式下不可用。缓存关键词过滤作用于已捕获的请求/响应内容（超过截断上限的部分不参与匹配）；捕获内容先按设置截断再保存。
- 后台缓存落库为单实例内的串行任务（由 Redis 队列协调，多实例同时运行也不会重复写入，但优雅退出时的刷新只覆盖当前实例队列）。
- lite 模式使用 SQLite（WAL 模式、单写者），适合单机中小流量部署；管理员会话同样保存在进程内存，服务重启后需要重新登录。
- 前端通过 `server.dist_dir` 由 Go 服务托管；若修改 `server.listen` 或通过反向代理对外提供，请同步调整 `server.public_base_url`（或 `trust_proxy_headers`），以保证展示的 BaseURL 可被客户端访问。
- 后端 API 返回的消息已覆盖八种语言；缺少翻译的消息回退为英文。

---

## 参与贡献

感谢您考虑为 eeRouter 项目做出贡献！

请：

1. Fork 仓库并创建功能分支；
2. 保持改动聚焦，遵循现有 Go / Vue 风格（不引入新的前端框架，后端使用标准库 `net/http`）；
3. 本系统支持八种语言（`en`、`zh`、`fr`、`ru`、`es`、`ar`、`ja`、`ko`）；新增界面文本时请同步更新**全部**语言包，以英文为准；
4. 提交 PR 前运行 `go test ./...`、`npm run typecheck`、`npm run build`；
5. 较大功能请先开 Issue 对齐设计。

---

## 许可证

eeRouter 程序是采用 [MIT 许可证](LICENSE) 的开源软件。
