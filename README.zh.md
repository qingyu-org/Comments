<p align="center">
  <img src="./assets/logo.png" alt="清羽评论图标" width="128" height="128">
</p>

<h1 align="center">清羽评论</h1>

<p align="center">
  可自托管的现代评论系统，适合博客、网站与各类 Web 应用——<br>
  基于 <a href="https://github.com/ArtalkJS/Artalk">Artalk</a> 持续维护的分支版本。
</p>

<p align="center">
  <a href="https://github.com/qingyu-org/Comments/releases"><img src="https://img.shields.io/github/v/release/qingyu-org/Comments?style=flat-square&label=%E6%9C%80%E6%96%B0%E7%89%88%E6%9C%AC" alt="最新版本"></a>
  <a href="https://github.com/qingyu-org/Comments/pkgs/container/comments"><img src="https://img.shields.io/badge/GHCR-qingyu--org%2Fcomments-blue?style=flat-square" alt="GHCR 镜像"></a>
  <a href="https://github.com/qingyu-org/Comments/blob/master/LICENSE"><img src="https://img.shields.io/github/license/qingyu-org/Comments?style=flat-square&label=%E8%AE%B8%E5%8F%AF%E8%AF%81" alt="许可证"></a>
</p>

<p align="center">
  <a href="https://artalk.js.org/zh/guide/deploy.html">部署文档</a> ·
  <a href="https://github.com/qingyu-org/Comments/releases">版本发布</a> ·
  <a href="https://github.com/qingyu-org/Comments/pkgs/container/comments">容器镜像</a> ·
  <a href="./README.md">English</a> ·
  <a href="./README.ja.md">日本語</a>
</p>

---

## 项目简介

**清羽评论**（`qingyu-comments`）是 [ArtalkJS/Artalk](https://github.com/ArtalkJS/Artalk) 的自维护分支。上游 Artalk 是一个直观、功能丰富的可自托管评论系统，后端使用 Go 编写，前端使用原生 JavaScript，支持 Docker、SQLite、MySQL、PostgreSQL 等部署方式。

本仓库主要面向后端能力、管理端体验和自托管部署场景。访客端评论组件、公开接口以及上游的基础功能保持兼容；新增内容集中在评论审核、多智能体助手、安全防护、管理端控制台、登录与账号自助、图片上传、IP 属地和发布流程。

## 功能亮点

- **轻量客户端**：约 40 KB 的原生 JavaScript，不依赖前端框架。
- **高效服务端**：Go 编写的单一二进制，支持 Docker 一键部署。
- **自托管与隐私优先**：评论数据保存在自己的数据库中。
- **完整审核能力**：关键词拦截、验证码、Akismet、云端审核与可选的 AI 审核。
- **多智能体评论助手**：每个助手拥有独立评论身份，可按站点与路径划分范围，并分别设置提示词、正文选择器、上下文与限额。
- **现代化管理端**：基于 React 重写的控制台，提供安全防护、审核记录、数据迁移与用户自助账户页面。
- **兼容的客户端接口**：评论组件的接口与核心行为保持与上游一致。

## 快速开始

使用 Docker 启动服务：

```bash
docker run -d \
  --name artalk \
  -p 8080:23366 \
  -v "$(pwd)/data:/data" \
  -e "TZ=Asia/Shanghai" \
  -e "ATK_SERVER_LOCALE=zh-CN" \
  -e "ATK_SITE_NAME=清羽评论" \
  -e "ATK_SITE_URL=https://example.com" \
  ghcr.io/qingyu-org/comments:latest
```

容器镜像发布在 GitHub Container Registry：

- `ghcr.io/qingyu-org/comments:latest`
- `ghcr.io/qingyu-org/comments:<版本号>`（例如 `v2.12.2`）

国内访问 `ghcr.io` 较慢时，可以尝试镜像站：

```bash
docker pull ghcr.jnu.edu.cn/qingyu-org/comments:latest
```

在页面中接入评论组件：

```ts
Artalk.init({
  el: '#Comments',
  site: '清羽评论',
  server: 'https://artalk.example.com',
  pageKey: '/2018/10/02/hello-world.html',
})
```

生产环境建议挂载独立的数据目录，并通过环境变量或配置文件注入数据库、管理员、邮件、OAuth 和 AI 密钥，不要把密钥提交到仓库。二进制文件、源码构建与其他部署方式请参考 [部署文档](https://artalk.js.org/zh/guide/deploy.html)。

## 与上游的关系

清羽评论是 [ArtalkJS/Artalk](https://github.com/ArtalkJS/Artalk) 的自维护分支。

- 上游仓库：[ArtalkJS/Artalk](https://github.com/ArtalkJS/Artalk)
- 本仓库：[qingyu-org/Comments](https://github.com/qingyu-org/Comments)
- 上游文档：[artalk.js.org](https://artalk.js.org)
- 主分支基于 `upstream/master`；定制提交保留在本仓库，上游变更按需手工合并。**不保证持续跟随上游**，升级或降级前请先阅读下面的兼容说明。
- 本仓库不单独发布 npm 前端包；访客端评论组件以上游版本为基础，主要维护服务端与管理端。

### 本仓库当前状态

- 基线：`upstream/master`（2026-11-22，`d284efa6`）。
- 提交结构：定制内容按功能拆分为 `upstream/master` 之上的若干提交（服务端能力、管理端前端、文档与发布流程各自独立），后续改动继续按功能追加；发生冲突时集中在少数文件，变基一次即可处理。
- 管理端：`ui/artalk-sidebar` 已重写为 React 19 + HeroUI v3 + Tailwind CSS v4 + TanStack Router / Query 的控制台，接口仍是同一套 `/api/v2`，可在评论组件 iframe 内运行，9 种语言齐备且不含部署相关的硬编码信息。
- 兼容性：公开接口、评论组件的 events 与前端配置项保持与上游一致；后端 `artalk.yml` 使用本仓库的分组布局，旧版扁平配置会在启动时自动迁移并备份，新增能力默认关闭、按需开启。

### 升级、降级与数据兼容

- **可以从上游 Artalk 升级到本仓库。** 换成本仓库编译的程序、沿用原来的 `artalk.yml` 启动即可：启动时会把旧版扁平配置迁移为 `server` / `storage` / `site` / `content` / `security` / `notify` / `auth` 分组布局，原文件备份为 `artalk.yml.bak-<时间戳>`，旧环境变量名继续可用；同时自动补齐新增的表与字段（`moderation_logs`、`security_events`、`ip_bans` 三张表和 `users.is_ai_assistant` 等字段），账号绑定表会先清理重复行再加唯一索引。数据库只新增、不删除既有数据；配置文件只做结构与键名重排，值保持不变，原文件已先行备份。新增配置段（`security`、`site.console`、`server.http.trusted_proxies` 等）留空即沿用原有行为。
- **不保证持续跟随上游。** 上游变更按需手工合并，本仓库的数据库结构、配置项和管理端会继续演进；不要把本仓库当作上游的实时镜像。
- **可能无法降级回上游。** 本仓库写过的数据库可能包含上游不认识的表和字段。降级前请先在「数据迁移」页导出，并单独备份数据库文件与 `artalk.yml`。
- **导出格式与上游一致。** 管理端「迁移」页导出的 `.artrans` 文件由未改动的上游导出逻辑生成，与上游 Artalk 格式完全相同；导入同样接受上游与本仓库的备份，评论数据可以向任一方向迁移。
- **评论数据没问题，站点访问数据可能丢失。** `.artrans` 只遍历评论表，并为每条评论带上对应用户、页面和站点信息；它不包含页面 PV、UV 或访问日志，也不包含本仓库新增的审核记录、安全事件与封禁名单。需要保留这些数据请直接备份数据库文件（例如 SQLite 的 `data/artalk.db`）。

## 相对上游的改动

### AI 评论审核

在原有审核器基础上增加了可选的 AI 审核。AI 审核默认异步执行，评论提交后先按原有流程显示，检测结果返回后再根据结果设置待审或更新内容。

- 昵称和评论正文会一起发送给审核器，审核输入形如 `昵称: 评论正文`。
- 只将评论正文中的命中内容替换为 `***`；昵称命中时不修改昵称，直接将评论设为待审。
- 审核前会生成适合模型理解的纯文本：Markdown 超链接保留链接文本，图片替换为 `[图片]`，表情包图片和 HTML 标签不会作为语义内容发送。
- 支持四种接口模式：`responses`（OpenAI Responses API）、`chat_completions`（OpenAI Chat Completions API）、`anthropic_messages`（Claude Messages API）与 `deepseek_json_output`（DeepSeek Chat Completions API）。
- JSON Schema 和输出结构由 Artalk 内置，固定返回 `sensitive` 与非空的 `reason`；`output_format` 可切换 `json_schema` / `json_object`，后者仅适用于 `chat_completions` 与 `anthropic_messages`。
- AI 审核提示词可编辑，默认规则覆盖广告推广、垃圾信息、违法、色情、暴力威胁、仇恨骚扰、隐私泄露和政治敏感内容。
- 思考模式可配置，默认关闭以减少 token 消耗；AI 请求失败时可按 `content.moderation.api_fail_block` 决定放行或转为待审。

示例配置：

~~~yaml
content:
  moderation:
    ai:
      enabled: true
      api_type: responses
      base_url: https://api.openai.com/v1
      api_key: "sk-..."
      model: gpt-5-mini
      max_tokens: 256
      disable_thinking: true
      prompt: >-
        你是评论内容审核分类器。仅判断昵称和评论正文是否敏感，普通交流和技术讨论返回正常。
~~~

`base_url` 必须填写到 `/v1`，不要在末尾增加斜杠。详细字段可参考 [中文配置示例](./conf/artalk.example.zh-CN.yml) 和 [环境变量文档](./docs/docs/zh/guide/env.md)。

### AI 评论助手

在管理端「智能体」页可以创建多个评论助手。每个助手是独立的评论身份，按站点与路径划分生效范围（例如 `/post/*`、`/docs/*`，留空表示全部）。一条评论最多由一个助手回复：直接回复某助手时由它接手；否则由被点名且允许相应触发方式的助手处理；都没有时，才从范围内允许自动回复的助手中按优先级选择。助手默认只在被提及或直接回复时发言，自动回复需在编辑页显式开启；范围留空而开启自动回复时，界面会提示实际生效范围。

- 每个助手可单独设置提示词、正文选择器与排除选择器、上下文来源（回复链 / 页面 / 两者 / 不携带）、上下文条数与最大轮数，并可覆盖全局模型配置；留空即沿用全局默认。
- 范围外被点名或直接回复时，可回复一条固定说明，不调用模型；普通范围外评论不会触发。
- 页面正文无法获取或模型请求失败时回复固定提示，具体错误记录到智能体活动日志；管理端「测试」可预览范围匹配与正文提取结果，且不调用模型。
- 支持 `responses`、`chat_completions`、`anthropic_messages` 和 `deepseek_json_output` 四种接口模式。
- `daily_limit`（默认 40）和 `user_hourly_limit`（默认 5）分别限制每个助手的每日总调用次数和单用户每小时调用次数；超限时直接保存固定回复，不调用 AI 服务。
- 旧版 `content.assistant` 配置在首次升级时导入为第一个助手；此后以数据库中的智能体配置为准，YAML 中的旧字段仅用于迁移和全局模型默认值。

### 评论拦截

`content.moderation.intercept` 提供同步的本地关键词拦截：用逗号分隔关键词，同时匹配昵称与评论正文；命中后返回 HTTP `400`，阻止保存与通知，并把被拒绝的内容记录到审核日志。

### 安全防护

在原有「操作计数 + 验证码」之外，新增可选的限频、封禁与攻击记录能力（`security` 配置段，默认关闭）：

- 限频同时按单 IP 与全站统计，窗口分为每分钟、每小时、每天，`0` 表示不限制。
- 超限动作可选：要求验证码（复用原有 `need_captcha` 响应，官方前端组件无需改动）、直接拒绝（`429`）或封禁 IP（`403`）。
- 自动封禁：统计窗口内反复被拦截的 IP 自动写入黑名单，时长可配，`-1` 表示永久。
- 黑/白名单支持单个 IP 与 CIDR 网段；配置文件中的黑名单同步到内存后只读，手动与自动封禁的条目存入 `ip_bans` 表。
- 被拦截的请求写入 `security_events` 表（含 IP 属地、路径、UA、站点、账号、计数），按保留天数自动清理，并提供按类型、日期、高频 IP 与高频路径汇总的攻击报表。
- 管理员与白名单 IP 不计数；只统计写操作请求；启用后原有的 `LimiterGuard` 自动让位，避免重复计数和重复挑战。
- 管理端「安全防护」页面接管了 `security` 段——限频与不计入限频的路径、黑白名单、封禁名单、报表与逐条记录——可在线上修改，不重启服务；验证码设置位于「站点配置 → 验证码」。

### 管理端控制台

`ui/artalk-sidebar` 是评论组件用 iframe 打开的那一页，已用当前主流技术栈整体重写：

- React 19 + HeroUI v3 + Tailwind CSS v4（oklch 设计变量），路由用 TanStack Router（hash 模式），服务端状态交给 TanStack Query。
- 页面涵盖总览、评论、审核、页面、用户、站点、迁移、设置、安全、智能体与账户，并共用一套外壳——桌面为左侧菜单栏，中等宽度收成图标栏，手机上变成底部标签栏，同一份构建在 iframe 与完整浏览器窗口里都成立。
- 控制台分「管理 / 用户」两种视角：管理员在左侧顶部切换，普通用户只会看到「我的」页面（我的评论、账户），菜单、路由与数据范围都随视角变化。
- 登录页内置在控制台里：密码登录、邮箱验证码注册、找回密码，以及后端启用后的第三方登录；当控制台自身的域名不在可信域名列表时，第三方按钮会禁用并给出说明。
- 评论列表没有重写：页面直接挂载评论组件自己的列表元素，渲染、回复、审核与 AI 助手的行为与公开版本完全一致。
- 控制台可在「站点配置」页修改名称、图标、介绍、验证码，并注入自定义 CSS / JS；站点信息存放在 `site.console` 段，由 `GET/PUT /api/v2/sidebar/console` 读写。
- 控制台的 9 种语言保持同步，且不含任何与具体部署相关的个人化内容。

### 其他改动

- 审核记录与智能体活动日志、审核快捷操作、总览页面，以及默认中文、支持 9 种语言的管理端。
- 通用 OAuth 2.0 登录与 OIDC SSO 令牌交换。
- 用户自助账户页面：修改密码、绑定/解绑第三方账号与安全设置。
- 新增 Lsky Pro 兰空图床 API 上传，同时保留 Upgit 上传方式。
- IPv6 的 ip2region 数据库可单独配置。
- 独立的持续集成、持续交付与 Docker 发布流程：手动触发发布，容器镜像发布到 GitHub Container Registry。

上游评论接口与基础能力继续可用，包括 Markdown、嵌套评论、多站点管理、邮件通知、验证码、关键词审核、多种数据库、Docker 部署、多语言、暗色模式、懒加载、灯箱和 IP 属地。

## 本地调试

### 环境要求

- Go 版本以 [go.mod](./go.mod) 为准。
- Node.js 与 pnpm 版本以根目录 [package.json](./package.json) 为准。

启动后端服务：

~~~powershell
go run . -c .\artalk.yml server --host 127.0.0.1 --port 23366
~~~

启动管理端开发服务器：

~~~powershell
pnpm dev:sidebar
~~~

开发调试时不需要先构建整个项目；管理端开发服务器提供热更新，只有发布或验证产物时才需要执行构建。

### 创建管理员

首次启动前可以执行：

~~~powershell
go run . -c .\artalk.yml admin --name admin --email admin@example.com --password "替换成强密码"
~~~

仓库不提供固定的默认管理员密码，请使用自己的强密码。

默认本地数据位置为 `.\data\artalk.db` 与 `.\data\artalk.log`；`data/`、`artalk.yml` 和日志文件已加入 `.gitignore`，不会进入 Git 提交。

## 同步上游

~~~powershell
git remote add upstream https://github.com/ArtalkJS/Artalk.git
git fetch upstream
git rebase upstream/master
~~~

如果上游改动与本仓库的定制功能发生冲突，应优先检查审核器、配置结构、管理端页面和发布流程。完成变基后重新执行后端测试和管理端构建。

## 致谢

清羽评论离不开 [ArtalkJS/Artalk](https://github.com/ArtalkJS/Artalk) 的作者与贡献者。评论组件、核心评论系统、配置模型与文档基础均来自上游 Artalk，本分支在此基础上继续维护，谨此致谢；同时也感谢为本仓库以及所依赖的开源项目作出贡献的每一位参与者。

[![贡献者](https://contrib.rocks/image?repo=qingyu-org/Comments)](https://github.com/qingyu-org/Comments/graphs/contributors)

## 许可证

本项目遵循 [MIT 许可证](./LICENSE)。
