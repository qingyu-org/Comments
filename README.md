<p align="center">
<img src="https://user-images.githubusercontent.com/22412567/171680920-6e74b77c-c565-487b-bff1-4f94976ecbe7.png" alt="Qingyu Comments" width="100%">
</p>

# Qingyu Comments

[![Latest Release](https://img.shields.io/github/v/release/qingyu-org/Commits?style=flat-square)](https://github.com/qingyu-org/Commits/releases)
[![GHCR](https://img.shields.io/badge/ghcr.io-qingyu--org%2Fcommits-blue?style=flat-square)](https://github.com/qingyu-org/Commits/pkgs/container/commits)
[![Go Reference](https://pkg.go.dev/badge/github.com/artalkjs/artalk/v2.svg)](https://pkg.go.dev/github.com/artalkjs/artalk/v2)
[![License](https://img.shields.io/github/license/qingyu-org/Commits?style=flat-square)](./LICENSE)

[Documentation](https://artalk.js.org/en/guide/deploy.html) • [Releases](https://github.com/qingyu-org/Commits/releases) • [Container images](https://github.com/qingyu-org/Commits/pkgs/container/commits) • [简体中文](./README.zh.md) • [日本語](./README.ja.md)

Artalk is an intuitive yet feature-rich comment system, ready for immediate deployment into any blog, website, or web application.

- 🍃 Client ~40KB, crafted with pure Vanilla JS, framework-agnostic
- 🍱 Server powered by Golang, offering efficient and lightweight cross-platform performance
- 🐳 One-click deployment via Docker, ensuring ease and speed
- 🌈 Open-source software, self-hosted with privacy as a priority

This repository is **Qingyu Comments**, a self-maintained fork of [ArtalkJS/Artalk](https://github.com/ArtalkJS/Artalk). The upstream client API and core comment functionality remain compatible; this fork focuses on backend features, the administration console, and self-hosted deployments.

> **Read this before upgrading:** you can upgrade from upstream Artalk to this fork, but the fork **does not guarantee following upstream** and **may not be downgradable back to upstream**. The export format is promised to match upstream and comment data migrates cleanly; site visit data such as page PV counts and any UV/access logs collected outside Artalk is not part of the export and may be lost — back up the database file directly if you need it. See “Upgrading, downgrading and data compatibility” below.

## Fork and Upstream

- Upstream repository: [ArtalkJS/Artalk](https://github.com/ArtalkJS/Artalk)
- Current repository: [qingyu-org/Commits](https://github.com/qingyu-org/Commits)
- Upstream documentation: [artalk.js.org](https://artalk.js.org)
- `master` is based on `upstream/master`; fork-specific commits are kept here and merged manually. **Following upstream is not guaranteed** — read the data-compatibility notes below before upgrading or downgrading.
- The fork does not publish a separate npm client package. The frontend client remains based on the upstream package, while the server and administration console are maintained here.

### Current state of this fork

- Base: `upstream/master` (2026-11-22, `d284efa6`).
- History: the fork's customizations are split by feature across a handful of commits on top of upstream — server capabilities, administration frontend, documentation and CI — so a later rebase resolves conflicts in a handful of files in one pass.
- Size: roughly 330 files changed, +23.3k / −9.3k. The server accounts for ~125 files (~+12.4k) and `ui/artalk-sidebar` for ~122 files, while the visitor-facing `ui/artalk` client changes only 18 files by roughly 110 lines — the comment widget itself stays close to upstream.
- Administration console: `ui/artalk-sidebar` is a React 19 console built on HeroUI v3, Tailwind CSS v4, TanStack Router and TanStack Query. It talks to the same `/api/v2` endpoints as before, runs at 430px inside the widget's iframe, keeps every locale of the widget client and adds no hard-coded deployment details. See [Administration console](#administration-console).
- Accounts: upstream already provides password and social login. What this fork adds is what happens after login — self-service password changes, binding and unbinding third-party identities, and a security page — plus login and sign-up integrated into the sidebar so ordinary users can manage their own profile without the admin console.
- Compatibility: the public API and the widget's events and frontend options match upstream; the backend `artalk.yml` uses this fork's grouped layout, and a legacy flat config is migrated automatically with a backup. Every addition is opt-in and off by default.

### Upgrading, downgrading and data compatibility (read first)

- **Upgrading from upstream Artalk to this fork is supported.** Drop in a binary built from this repository and start it with your existing `artalk.yml`: on start it migrates the legacy flat configuration into the `server` / `storage` / `site` / `content` / `security` / `notify` / `auth` layout, backs the original up as `artalk.yml.bak-<timestamp>`, and keeps the old environment variable names working. It also creates the tables and columns the fork added (`moderation_logs`, `security_events`, `ip_bans` and `users.is_ai_assistant`), and de-duplicates the auth-identity table before adding its unique indexes. Nothing is deleted from the database: it only gains tables and columns. The config is re-grouped and renamed with its values preserved — a few deprecated keys are folded into their new homes (for example `allow_origins` → `server.trusted_domains`), and the original file is backed up first. The new configuration sections (`security`, `site.console`, `server.http.trusted_proxies`, …) are optional — left empty they keep the old behaviour, and with `security.enabled: false` the upstream limiter still runs. The administration console is replaced wholesale and holds no data.
- **Following upstream is not guaranteed.** Upstream changes are merged by hand as needed, but the fork's schema, configuration and console keep moving ahead. Do not treat this repository as a live mirror of upstream, and do not assume a new upstream behaviour will appear here automatically.
- **Downgrading to upstream may not work.** A database written by this fork may contain tables and columns an upstream release does not know. Reverse compatibility only covers the Artalk tables both sides share. Before downgrading, export from the *Transfer* page and back up the database file and `artalk.yml` separately.
- **The export format is identical to upstream — that is a promise.** The console's *Transfer* page produces `.artrans` archives with the untouched upstream export handler, so the format matches upstream Artalk exactly. Import accepts backups from upstream and from this fork, so comment data can move in either direction.
- **Comment data is safe; site visit data may be lost.** `.artrans` walks the comments table and embeds the matching user, page and site fields. It does not contain page PV counts, nor any UV or access logs collected outside Artalk, nor the fork's moderation logs, security events and ban list. Those do not come back from an export after a migration or downgrade; back up the database file itself (for example `data/artalk.db` for SQLite) if you need them.

## Differences from Upstream

### AI comment moderation

The fork adds optional asynchronous AI moderation to the existing moderation pipeline. It supports OpenAI Responses, OpenAI Chat Completions, and DeepSeek JSON Output, with built-in JSON Schema output, editable prompts, configurable thinking mode, and configurable behavior when the provider request fails.

### AI comment assistants

The administration console's **Agents** page creates any number of comment assistants. Each assistant is its own comment identity, scoped by site and path (`/post/*`, `/docs/*`; empty means all). A comment receives at most one assistant reply: a direct reply wakes exactly that assistant; otherwise a mentioned assistant that allows the current trigger handles it; only then does an automatic assistant within scope win by priority. Assistants start out reply-only (mention or direct reply), and automatic replies must be enabled explicitly; when the scope is empty the editor warns that the whole range applies.

- Each assistant sets its own prompt, content and exclude selectors, context source (thread, page, both, or none), context count and round limit, and may override the global model settings; empty fields inherit the global defaults.
- An out-of-scope mention or direct reply can post a fixed explanation without calling the model; ordinary out-of-scope comments stay silent.
- A failed page fetch or provider request posts a fixed message and records the error in the agent activity log. The **Test** panel previews scope matching and page extraction without calling the model.
- Supported API types are `responses`, `chat_completions`, `anthropic_messages`, and `deepseek_json_output`.
- `daily_limit` (default 40) and `user_hourly_limit` (default 5) cap each assistant; over-limit requests save a fixed local reply without calling the provider.
- The legacy `content.assistant` settings are imported as the first assistant on upgrade. After that the database is authoritative, and the YAML fields only drive migration and global model defaults.

See the [Chinese config example](./conf/artalk.example.zh-CN.yml) and the [environment variable reference](./docs/docs/en/guide/env.md) for the remaining settings.

Each assistant is stored as its own user identity, separate from its configurable email address. This keeps avatar customization available while preventing reply notifications from being sent to the assistant itself. Replies generated by an assistant still send normal notifications to the original commenter. Assistant comments remain available in the administration console's activity log, and existing databases are upgraded automatically; existing users and comments remain unchanged.

### Comment interception

Synchronous local keyword interception is available under `content.moderation.intercept`. Enter comma-separated keywords to match against both the nickname and comment content. A match returns HTTP `400`, prevents persistence and notifications, and records the rejected content in the moderation log. The feature is disabled by default and uses a small local list to avoid external dictionary and performance overhead.

### Security hardening

An opt-in `security` block (off by default) adds rate limiting, banning and attack records on top of the existing captcha action counter:

- Requests are counted per IP and globally over minute, hour and day windows; `0` means unlimited.
- A trip can require the captcha (reusing the existing `need_captcha` response, so the official widget needs no change), reject with `429`, or ban the IP with `403`.
- IPs that keep tripping inside a configured window are auto-banned; manual and CIDR bans live in `ip_bans`, config-file bans are read-only in the console.
- Blocked requests are stored in `security_events` (IP region, path, UA, site, account, counts), pruned after a retention period, and aggregated into a report by kind, day, top IPs and top paths.
- Admins and whitelisted IPs are not counted; only write methods are; the legacy `LimiterGuard` yields when security is enabled so nothing is counted or challenged twice.
- The console's **Security** page owns the `security` block — limits, exempt paths, whitelist and blacklist, bans, report and records — and edits it in place (a YAML patch that preserves comments, applied without a restart). Captcha settings (enable, provider, keys) are site configuration and live under **Site settings → Captcha**, stored as `site.captcha`. **System settings** no longer lists either block.

### Administration console

`ui/artalk-sidebar` is the page the widget opens in an iframe. This fork rebuilds it from scratch on a current stack instead of the previous Vue components:

- React 19, HeroUI v3 (`@heroui/react` + `@heroui/styles`), Tailwind CSS v4 with an oklch token theme, TanStack Router (hash history, so it keeps working inside the iframe) and TanStack Query for server state.
- Pages keep their previous behavior — dashboard, comments, moderation, pages, users, sites, transfer, settings, security and account — and share one shell: a left sidebar on desktop that narrows to an icon rail on medium screens and becomes a bottom tab bar on phones, so the same build works inside the 430px iframe and in a full browser window.
- The console has two faces. An admin switches between the management pages and "my pages" (their own comments, their own account) at the top of the sidebar; everybody else only ever sees the second one, and the menu, the routes and the data scope all follow that choice.
- The login screen is part of the console: password sign-in, sign-up with an email verification code, password reset, and third-party providers when the backend enables them. Provider buttons are disabled with an explanation when the console's own origin is not in the trusted domain list, since the callback would be rejected.
- The comment list is not reimplemented: the page mounts the widget's own list element, so rendering, replying, moderation and AI-assistant behavior stay exactly as the public client does them.
- Every request still goes through the widget's API client (`ctx.getApi()`), so tokens, guest credentials and error messages behave as before; the backend was not changed for this rewrite.
- One component per job: every list pages through the same pager (page numbers with gaps, first/last jumps, a live total and a page-size picker that remembers the choice), and every comment card takes its look from one stylesheet (`src/styles/comments.css`) instead of the widget defaults.
- The console is brandable from its own **Console** page (name, icon, description, custom CSS/JS), stored in `site.console` and served by `GET/PUT /api/v2/sidebar/console`; captcha settings live in `site.captcha`; the name and description also appear on the sign-in screen.
- **My account** is the single page for the profile form, the credential change, linked identities and sign-out; the avatar in the corner opens a small menu that jumps to that page, switches between the management and visitor views, and signs out. Inside the widget iframe the host page's close button can cover the avatar, but every one of those actions is also reachable from the navigation and from that page.
- All nine locales of the console are kept in sync (`src/i18n-en.ts` defines the message schema), and it contains no deployment-specific values.

### Other fork-specific changes

- Moderation and AI assistant logs, review actions, dashboard pages, and an administration console that defaults to Chinese and ships nine locales.
- Generic OAuth 2.0 login and OIDC SSO token exchange.
- Direct Lsky Pro image hosting uploads, while Upgit remains available.
- Separate IPv6 ip2region database configuration.
- Fork-specific CI/CD and Docker publishing workflows. Releases are triggered manually, and container images are published to GitHub Container Registry.

The upstream comment API and basic capabilities remain available, including Markdown, nested comments, multi-site management, notifications, CAPTCHA, keyword moderation, database options, Docker deployment, localization, dark mode, lazy loading, lightbox support, and IP region display.

## Syncing Upstream

~~~bash
git remote add upstream https://github.com/ArtalkJS/Artalk.git
git fetch upstream
git rebase upstream/master
~~~

After rebasing, review conflicts in the moderation pipeline, configuration metadata, administration console, and release workflows. Run the backend tests and administration console build before publishing.

## Features

<!-- prettier-ignore-start -->

<!-- features -->
* [Sidebar](https://artalk.js.org/guide/frontend/sidebar.html): Quick management, intuitive browsing
* [Social Login](https://artalk.js.org/guide/frontend/auth.html): Fast login via social accounts
* [Email Notification](https://artalk.js.org/guide/backend/email.html): Various sending methods, email templates
* [Diverse Push](https://artalk.js.org/guide/backend/admin_notify.html): Multiple push methods, notification templates
* [Site Notification](https://artalk.js.org/guide/frontend/sidebar.html): Red dot marks, mention list
* [Captcha](https://artalk.js.org/guide/backend/captcha.html): Various verification types, frequency limits
* [Comment Moderation](https://artalk.js.org/guide/backend/moderator.html): Content detection, spam interception
* [Image Upload](https://artalk.js.org/guide/backend/img-upload.html): Custom upload, supports image hosting
* [Markdown](https://artalk.js.org/guide/intro.html): Supports Markdown syntax
* [Emoji Pack](https://artalk.js.org/guide/frontend/emoticons.html): Compatible with OwO, quick integration
* [Multi-Site](https://artalk.js.org/guide/backend/multi-site.html): Site isolation, centralized management
* [Admin](https://artalk.js.org/guide/backend/multi-site.html): Password verification, badge identification
* [Page Management](https://artalk.js.org/guide/frontend/sidebar.html): Quick view, one-click title navigation
* [Page View Statistics](https://artalk.js.org/guide/frontend/pv.html): Easily track page views
* [Hierarchical Structure](https://artalk.js.org/guide/frontend/config.html#nestmax): Nested paginated list, infinite scroll
* [Comment Voting](https://artalk.js.org/guide/frontend/config.html#vote): Upvote or downvote comments
* [Comment Sorting](https://artalk.js.org/guide/frontend/config.html#listsort): Various sorting options, freely selectable
* [Comment Search](https://artalk.js.org/guide/frontend/sidebar.html): Quick comment content search
* [Comment Pinning](https://artalk.js.org/guide/frontend/sidebar.html): Pin important messages
* [View Author Only](https://artalk.js.org/guide/frontend/config.html): Show only the author's comments
* [Comment Jump](https://artalk.js.org/guide/intro.html): Quickly jump to quoted comment
* [Auto Save](https://artalk.js.org/guide/frontend/config.html): Content loss prevention
* [IP Region](https://artalk.js.org/guide/frontend/ip-region.html): Display user's IP region
* [Data Migration](https://artalk.js.org/guide/transfer.html): Free migration, quick backup
* [Image Lightbox](https://artalk.js.org/guide/frontend/lightbox.html): Quick integration of image lightbox
* [Image Lazy Load](https://artalk.js.org/guide/frontend/img-lazy-load.html): Lazy load images, optimize experience
* [Latex](https://artalk.js.org/guide/frontend/latex.html): Integrate Latex formula parsing
* [Night Mode](https://artalk.js.org/guide/frontend/config.html#darkmode): Switch to night mode
* [Extension Plugin](https://artalk.js.org/develop/plugin.html): Create more possibilities
* [Multi-Language](https://artalk.js.org/guide/frontend/i18n.html): Switch between multiple languages
* [Command Line](https://artalk.js.org/guide/backend/config.html): Command line operation management
* [API Documentation](https://artalk.js.org/http-api.html): Provides OpenAPI format documentation
* [Program Upgrade](https://artalk.js.org/guide/backend/update.html): Version check, one-click upgrade
<!-- /features -->

<!-- prettier-ignore-end -->

## Installation

Deploy the Qingyu Comments server with Docker in one step:

```bash
docker run -d \
    --name artalk \
    -p 8080:23366 \
    -v $(pwd)/data:/data \
    -e "TZ=America/New_York" \
    -e "ATK_SERVER_LOCALE=en" \
    -e "ATK_SITE_NAME=Qingyu Comments" \
    -e "ATK_SITE_URL=https://example.com" \
    ghcr.io/qingyu-org/commits:latest
```

Container images are published to GitHub Container Registry:

- `ghcr.io/qingyu-org/commits:latest`
- `ghcr.io/qingyu-org/commits:<version>`

The old Docker Hub image (`willowgod/commits`) is no longer updated. If `ghcr.io` is slow or unavailable in mainland China, try the mirror:

```bash
docker pull ghcr.jnu.edu.cn/qingyu-org/commits:latest
```

Integrate Artalk Client into your webpage:

<!-- prettier-ignore-start -->

```ts
Artalk.init({
  el:      '#Comments',
  site:    'Qingyu Comments',
  server:  'https://artalk.example.com',
  pageKey: '/2018/10/02/hello-world.html'
})
```

<!-- prettier-ignore-end -->

We offer various installation methods, including binary files, go install, and package managers for Linux distributions.

[**Learn More →**](https://artalk.js.org/en/guide/deploy.html)

## For Developers

Pull requests are welcome!

See [Development](https://artalk.js.org/en/develop/) and [Contributing](./CONTRIBUTING.md) for information on working with the codebase, getting a local development setup, and contributing changes.

## Contributors

Your contributions enrich the open-source community, fostering learning, inspiration, and innovation. We deeply value your involvement. Thank you for being a vital part of our community! 🥰

[![](https://contrib.rocks/image?repo=qingyu-org/Commits)](https://github.com/qingyu-org/Commits/graphs/contributors)

## Stargazers

[![Stargazers repo roster for @qingyu-org/Commits](https://reporoster.com/stars/qingyu-org/Commits)](https://github.com/qingyu-org/Commits/stargazers)

## License

[MIT](./LICENSE)
