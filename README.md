<p align="center">
  <img src="./assets/logo.png" alt="Qingyu Comments logo" width="128" height="128">
</p>

<h1 align="center">Qingyu Comments</h1>

<p align="center">
  A self-hosted, modern comment system for blogs, websites and web applications —<br>
  an actively maintained fork of <a href="https://github.com/ArtalkJS/Artalk">Artalk</a>.
</p>

<p align="center">
  <a href="https://github.com/qingyu-org/Comments/releases"><img src="https://img.shields.io/github/v/release/qingyu-org/Comments?style=flat-square&label=latest%20release" alt="Latest release"></a>
  <a href="https://github.com/qingyu-org/Comments/pkgs/container/comments"><img src="https://img.shields.io/badge/GHCR-qingyu--org%2Fcomments-blue?style=flat-square" alt="GHCR image"></a>
  <a href="https://github.com/qingyu-org/Comments/blob/master/LICENSE"><img src="https://img.shields.io/github/license/qingyu-org/Comments?style=flat-square&label=license" alt="License"></a>
</p>

<p align="center">
  <a href="https://artalk.js.org/en/guide/deploy.html">Documentation</a> ·
  <a href="https://github.com/qingyu-org/Comments/releases">Releases</a> ·
  <a href="https://github.com/qingyu-org/Comments/pkgs/container/comments">Container images</a> ·
  <a href="./README.zh.md">简体中文</a> ·
  <a href="./README.ja.md">日本語</a>
</p>

---

## Highlights

- **Lightweight client** — about 40 KB of framework-agnostic Vanilla JS.
- **Fast server** — written in Go, with a single binary and Docker deployment.
- **Self-hosted and private** — your comments stay in your own database.
- **Built-in moderation** — keyword interception, captcha, Akismet, cloud moderation and optional AI moderation.
- **Multi-agent AI assistants** — independent comment identities scoped by site and path, with per-agent prompts, selectors, context and limits.
- **Modern admin console** — a rebuilt React console with a security center, audit log, transfer tools and self-service accounts.
- **Familiar client API** — the widget API and core comment behavior remain compatible with upstream Artalk.

## Quick Start

Run the server with Docker:

```bash
docker run -d \
  --name artalk \
  -p 8080:23366 \
  -v "$(pwd)/data:/data" \
  -e "TZ=Asia/Shanghai" \
  -e "ATK_SERVER_LOCALE=en" \
  -e "ATK_SITE_NAME=Qingyu Comments" \
  -e "ATK_SITE_URL=https://example.com" \
  ghcr.io/qingyu-org/comments:latest
```

Container images are published to GitHub Container Registry:

- `ghcr.io/qingyu-org/comments:latest`
- `ghcr.io/qingyu-org/comments:<version>` (for example `v2.12.4`)

If `ghcr.io` is slow or unavailable in mainland China, try the mirror:

```bash
docker pull ghcr.jnu.edu.cn/qingyu-org/comments:latest
```

Then add the client to your page:

```ts
Artalk.init({
  el: '#Comments',
  site: 'Qingyu Comments',
  server: 'https://artalk.example.com',
  pageKey: '/2018/10/02/hello-world.html',
})
```

Binaries, source builds and further deployment options are covered in the [documentation](https://artalk.js.org/en/guide/deploy.html).

## Fork and Upstream

Qingyu Comments (`qingyu-comments`) is a self-maintained fork of [ArtalkJS/Artalk](https://github.com/ArtalkJS/Artalk).

- Upstream repository: [ArtalkJS/Artalk](https://github.com/ArtalkJS/Artalk)
- This repository: [qingyu-org/Comments](https://github.com/qingyu-org/Comments)
- Upstream documentation: [artalk.js.org](https://artalk.js.org)
- `master` is based on `upstream/master`; fork-specific commits live here and upstream changes are merged by hand. Following upstream automatically is not guaranteed — read the compatibility notes before upgrading or downgrading.
- The fork does not publish a separate npm client package. The widget client stays based on the upstream package, while the server and administration console are maintained here.

### Current state of this fork

- Base: `upstream/master` (2026-11-22, `d284efa6`).
- History: fork customizations are split by feature across a handful of commits on top of upstream — server capabilities, administration frontend, documentation and CI — so a later rebase resolves conflicts in a handful of files in one pass.
- Administration console: `ui/artalk-sidebar` is a React 19 console built on HeroUI v3, Tailwind CSS v4, TanStack Router and TanStack Query. It talks to the same `/api/v2` endpoints, runs inside the widget iframe, keeps every locale of the widget client and adds no hard-coded deployment details.
- Compatibility: the public API and the widget's events and frontend options match upstream; the backend `artalk.yml` uses this fork's grouped layout, and a legacy flat config is migrated automatically with a backup. Every addition is opt-in and off by default.

### Upgrading, downgrading and data compatibility

- **Upgrading from upstream Artalk to this fork is supported.** Drop in a binary built from this repository and start it with your existing `artalk.yml`: on start it migrates the legacy flat configuration into the `server` / `storage` / `site` / `content` / `security` / `notify` / `auth` layout, backs the original up as `artalk.yml.bak-<timestamp>`, and keeps the old environment variable names working. It also creates the tables and columns the fork added (`moderation_logs`, `security_events`, `ip_bans` and `users.is_ai_assistant`), and de-duplicates the auth-identity table before adding its unique indexes. Nothing is deleted from the database: it only gains tables and columns. The config is re-grouped and renamed with its values preserved, and the original file is backed up first. New configuration sections (`security`, `site.console`, `server.http.trusted_proxies`, …) are optional — left empty they keep the old behavior.
- **Following upstream is not guaranteed.** Upstream changes are merged by hand as needed, but the fork's schema, configuration and console keep moving ahead. Do not treat this repository as a live mirror of upstream.
- **Downgrading to upstream may not work.** A database written by this fork may contain tables and columns an upstream release does not know. Before downgrading, export from the **Transfer** page and back up the database file and `artalk.yml` separately.
- **The export format is identical to upstream.** The **Transfer** page produces `.artrans` archives with the untouched upstream export handler, and imports backups from both upstream and this fork.
- **Comment data is safe; site visit data may be lost.** `.artrans` walks the comments table and embeds the matching user, page and site fields. It does not contain page PV counts, UV or access logs, or the fork's moderation logs, security events and ban list. Back up the database file itself (for example `data/artalk.db` for SQLite) if you need them.

## Differences from Upstream

### AI comment moderation

Optional asynchronous AI moderation is integrated into the moderation pipeline. It supports OpenAI Responses, OpenAI Chat Completions, DeepSeek JSON Output and Claude Messages, with built-in JSON Schema output, editable prompts, configurable thinking mode, and configurable behavior when the provider request fails.

### AI comment assistants

The administration console's **Agents** page creates any number of comment assistants. Each assistant is its own comment identity, scoped by site and path (`/post/*`, `/docs/*`; empty means all). A comment receives at most one assistant reply: a direct reply wakes exactly that assistant; otherwise a mentioned assistant that allows the current trigger handles it; only then does an automatic assistant within scope win by priority. Assistants start out reply-only (mention or direct reply), and automatic replies must be enabled explicitly; when the scope is empty the editor warns that the whole range applies.

- Each assistant sets its own prompt, content and exclude selectors, context source (thread, page, both, or none), context count and round limit, and may override the global model settings; empty fields inherit the global defaults.
- An out-of-scope mention or direct reply can post a fixed explanation without calling the model; ordinary out-of-scope comments stay silent.
- A failed page fetch or provider request posts a fixed message and records the error in the agent activity log. The **Test** panel previews scope matching and page extraction without calling the model.
- Supported API types are `responses`, `chat_completions`, `anthropic_messages` and `deepseek_json_output`.
- `daily_limit` (default 40) and `user_hourly_limit` (default 5) cap each assistant; over-limit requests save a fixed local reply without calling the provider.
- The legacy `content.assistant` settings are imported as the first assistant on upgrade. After that the database is authoritative, and the YAML fields only drive migration and global model defaults.

### Comment interception

Synchronous local keyword interception is available under `content.moderation.intercept`. Enter comma-separated keywords to match against both the nickname and comment content. A match returns HTTP `400`, prevents persistence and notifications, and records the rejected content in the moderation log.

### Security hardening

An opt-in `security` block (off by default) adds rate limiting, banning and attack records on top of the existing captcha action counter:

- Requests are counted per IP and globally over minute, hour and day windows; `0` means unlimited.
- A trip can require the captcha (reusing the existing `need_captcha` response), reject with `429`, or ban the IP with `403`.
- IPs that keep tripping inside a configured window are auto-banned; manual and CIDR bans live in `ip_bans`, config-file bans are read-only in the console.
- Blocked requests are stored in `security_events` (IP region, path, UA, site, account, counts), pruned after a retention period, and aggregated into a report by kind, day, top IPs and top paths.
- Admins and whitelisted IPs are not counted; only write methods are; the legacy `LimiterGuard` yields when security is enabled.
- The console's **Security** page owns the `security` block — limits, exempt paths, whitelist and blacklist, bans, report and records — and edits it in place without a restart. Captcha settings live under **Site settings → Captcha**.

### Administration console

`ui/artalk-sidebar` is the page the widget opens in an iframe, rebuilt from scratch on a current stack:

- React 19, HeroUI v3 (`@heroui/react` + `@heroui/styles`), Tailwind CSS v4 with an oklch token theme, TanStack Router (hash history) and TanStack Query for server state.
- Pages keep their previous behavior — dashboard, comments, moderation, pages, users, sites, transfer, settings, security, agents and account — and share one shell: a left sidebar on desktop, an icon rail on medium screens and a bottom tab bar on phones.
- The console has two faces: an admin switches between management pages and "my pages" (their own comments and account) at the top of the sidebar; everybody else only sees the second one.
- The login screen is part of the console: password sign-in, sign-up with an email verification code, password reset, and third-party providers when the backend enables them.
- The comment list is not reimplemented: the page mounts the widget's own list element, so rendering, replying, moderation and AI-assistant behavior stay exactly as the public client does them.
- The console is brandable from its **Console** page (name, icon, description, custom CSS/JS), stored in `site.console` and served by `GET/PUT /api/v2/sidebar/console`.
- All nine locales of the console are kept in sync, and it contains no deployment-specific values.

### Other fork-specific changes

- Moderation and AI assistant logs, review actions, dashboard pages, and an administration console that defaults to Chinese and ships nine locales.
- Generic OAuth 2.0 login and OIDC SSO token exchange.
- Self-service account pages: password change, linked identities and security settings.
- Direct Lsky Pro image hosting uploads, while Upgit remains available.
- Separate IPv6 ip2region database configuration.
- Fork-specific CI/CD and Docker publishing workflows. Releases are triggered manually, and container images are published to GitHub Container Registry.

The upstream comment API and basic capabilities remain available, including Markdown, nested comments, multi-site management, notifications, captcha, keyword moderation, database options, Docker deployment, localization, dark mode, lazy loading, lightbox support and IP region display.

## Local Development

Requirements:

- Go version from [go.mod](./go.mod).
- Node.js and pnpm versions from the root [package.json](./package.json).

Start the backend:

```powershell
go run . -c .\artalk.yml server --host 127.0.0.1 --port 23366
```

Start the administration console dev server:

```powershell
pnpm dev:sidebar
```

The dev server provides hot reload; a full build is only needed for releases and artifact verification.

Create an administrator before the first start:

```powershell
go run . -c .\artalk.yml admin --name admin --email admin@example.com --password "a-strong-password"
```

Local data lives under `data/` (`artalk.db`, `artalk.log`), which is ignored by Git together with `artalk.yml`.

## Syncing Upstream

```bash
git remote add upstream https://github.com/ArtalkJS/Artalk.git
git fetch upstream
git rebase upstream/master
```

After rebasing, review conflicts in the moderation pipeline, configuration metadata, administration console and release workflows. Run the backend tests and administration console build before publishing.

## Acknowledgements

Qingyu Comments would not exist without the work of the [ArtalkJS/Artalk](https://github.com/ArtalkJS/Artalk) authors and contributors. The comment widget, core comment system, configuration model and documentation foundation come from upstream Artalk; this fork builds on top of them with gratitude. Thanks also to everyone who contributes to this repository and to the open-source projects it depends on.

[![Contributors](https://contrib.rocks/image?repo=qingyu-org/Comments)](https://github.com/qingyu-org/Comments/graphs/contributors)

## License

[MIT](./LICENSE)
