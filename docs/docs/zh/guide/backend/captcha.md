# 验证码

Artalk 内置图片验证码功能，你可以配置操作频率限制，当超过限度时激活验证码。

此外，你也可以接入各种验证服务提供商，获得多样化的验证功能。

目前 Artalk 支持：Turnstile、reCAPTCHA、hCaptcha、极验、Cap。

你可以在 [控制中心](../frontend/sidebar.md) 的「站点配置 → 验证码」中修改此配置，也可以通过 [配置文件](./config.md) 或 [环境变量](../env.md#验证码) 进行配置。

## 配置文件

完整的 `site.captcha` 配置如下：

```yaml
site:
  # 验证码
  captcha:
    enabled: true # 总开关
    always: false # 总是需要验证码
    captcha_type: image # 验证码类型
    action_limit: 3 # 激活验证码所需操作次数
    action_reset: 60 # 重置操作计数器超时 (单位：s, 设为 -1 不重置)
    # Turnstile
    # (https://www.cloudflare.com/products/turnstile/)
    turnstile:
      site_key: ''
      secret_key: ''
    # reCaptcha
    # (https://www.google.com/recaptcha/about/)
    recaptcha:
      site_key: ''
      secret_key: ''
    # hCaptcha (https://www.hcaptcha.com/)
    hcaptcha:
      site_key: ''
      secret_key: ''
    # Geetest 极验 (https://www.geetest.com)
    geetest:
      captcha_id: ''
      captcha_key: ''
    # Cap (https://github.com/tiagozip/cap)
    capjs:
      key_id: ''
      secret_key: ''
      api_endpoint: ''
```

- **always**：当该项为 `true` 时，总是需要输入验证码。
- **captcha_type**：验证码类型，可选：`image`、`turnstile`、`recaptcha`、`hcaptcha`、`geetest`、`capjs`。
- **action_limit**：激活评论所需的操作次数。
- **action_reset**：当时间超过该值时会重置操作计数器，单位为秒，设为 `-1` 将永不重置。

注：当 `always` 开启时，`action_limit` 和 `action_reset` 配置将失效。

## 配置举例

### 例 1

在 60s 时间范围内，当操作次数超过 3 次，将一直被要求输入验证码：

```yaml
site:
  captcha:
    action_limit: 3
    action_reset: 60
```

在 60s 后将自动重置计数器，即重新获得 3 次不用输入验证码的机会。

### 例 2

无论多少时间范围内，这个 IP 地址操作次数只要超过 5 次时，将一直被要求输入验证码：

```yaml
site:
  captcha:
    action_limit: 5
    action_reset: -1
```

### 例 3

总是要求输入验证码，无论这个 IP 操作多少次：

```yaml
site:
  captcha:
    always: true
```

## 操作的定义

一个 IP 地址的一次「评论、投票、图片上传、密码验证」都算作一次「操作」。

## Turnstile

[Turnstile](https://www.cloudflare.com/zh-cn/products/turnstile/) 是 Cloudflare 推出的无感验证服务，可在 CF 后台申请获得 `site_key` 和 `secret_key`，之后在 Artalk 控制中心的「站点配置 → 验证码」中填入 Key，并将 `captcha_type` 修改为 `turnstile` 即可。

图示：

<img src="/images/captcha/cf-turnstile-1.png" width="400px">

<img src="/images/captcha/cf-turnstile-2.png" width="400px">

对应配置文件如下：

```yaml
site:
  captcha:
    # 省略其他配置...
    captcha_type: turnstile
    turnstile:
      site_key: ''
      secret_key: ''
```

## reCAPTCHA

[reCAPTCHA](https://developers.google.com/recaptcha) 是 Google 推出的验证服务，Artalk 支持接入 reCAPTCHA v3。可在谷歌开发者后台申请获得 `site_key` 和 `secret_key`，之后在 Artalk 控制中心的「站点配置 → 验证码」中填入 Key，并将 `captcha_type` 修改为 `recaptcha` 即可。

对应配置文件如下：

```yaml
site:
  captcha:
    # 省略其他配置...
    captcha_type: recaptcha
    recaptcha:
      site_key: ''
      secret_key: ''
```

注：国内访问 Google API 也许需要配置系统代理。

reCAPTCHA 官方提供了用于测试的 Keys：[可见此处](https://developers.google.com/recaptcha/docs/faq?hl=en#id-like-to-run-automated-tests-with-recaptcha.-what-should-i-do)。

## hCaptcha

[hCaptcha](https://www.hcaptcha.com/) 是一个验证服务，可在其官网申请获得 `site_key` 和 `secret_key`，之后在 Artalk 控制中心的「站点配置 → 验证码」中填入 Key，并将 `captcha_type` 修改为 `hcaptcha` 即可。

对应配置文件如下：

```yaml
site:
  captcha:
    # 省略其他配置...
    captcha_type: hcaptcha
    hcaptcha:
      site_key: ''
      secret_key: ''
```

hCaptcha 官方提供了用于测试的 Keys：[可见此处](https://docs.hcaptcha.com/#integration-testing-test-keys)。

## Geetest 极验

Artalk 支持接入 [Geetest 极验](https://www.geetest.com/adaptive-captcha) 第四代行为验。

首先在 Geetest 官网注册账号申请获得 `captcha_id` 和 `captcha_key`，然后在 Artalk 控制中心的「站点配置 → 验证码」中填入，并将 `captcha_type` 修改为 `geetest` 即可。

对应配置文件如下：

```yaml
site:
  captcha:
    # 省略其他配置...
    captcha_type: geetest
    geetest:
      captcha_id: ''
      captcha_key: ''
```

## Cap

[Cap](https://github.com/tiagozip/cap)（文档：[trycap.dev](https://trycap.dev/)）是可自部署的验证服务。Artalk 对接 Cap 服务端（capd），在服务端验证一次性 token。

1. 按 Cap 文档部署 capd（例如 Docker 镜像 `tiago2/cap:4`）及 Valkey/Redis，在 Cap 控制台创建站点密钥。
2. 在 Cap 控制台的「Instance settings → Widget files」开启「Serve widget files from this server」，让 Cap 提供 `widget.js` 与 WebAssembly 文件（Cap 3 也可使用 `ENABLE_ASSETS_SERVER=true` 环境变量）。未开启时，Artalk 验证框会回退到 jsDelivr 上的 widget。
3. 在 Artalk 控制中心「站点配置 → 验证码」选择 Cap 并填写以下配置，或直接编辑配置文件：

```yaml
site:
  captcha:
    captcha_type: capjs
    capjs:
      key_id: 'YOUR_SITE_KEY'
      secret_key: 'YOUR_SITE_SECRET'
      api_endpoint: 'https://cap.example.com'
      widget_url: '' # 可选，留空使用 {api_endpoint}/assets/widget.js
      wasm_url: '' # 可选，留空使用 {api_endpoint}/assets/cap_wasm_bg.wasm
      hashwx_url: '' # 可选，留空使用 {api_endpoint}/assets/hashwx.wasm
```

`key_id` 是 Cap 站点密钥（Site key），`secret_key` 是该站点的 Secret key（通常以 `sk-` 开头，不是 `ADMIN_KEY`）。`api_endpoint` 填写 Cap 服务地址，不包含站点密钥或 `/siteverify` 路径。浏览器和 Artalk 服务端都需要能访问它；Artalk 使用 HTTPS 时 Cap 也应使用 HTTPS。密钥仅保存在服务端。如果在 Cap 中限制来源，请允许承载验证框的 Artalk 服务端来源。

`widget_url`、`wasm_url`、`hashwx_url` 分别是验证码 JS、WASM 求解器和 HashWX 求解器的地址，均可在控制台编辑，留空时使用 `{api_endpoint}/assets/...` 默认地址。支持 `http(s)://` 地址或以 `/` 开头的站内绝对路径。`widget_url` 留空且 Cap 服务端未提供 widget 文件时，会回退到固定版本的 jsDelivr widget（显式填写的 WASM / HashWX 地址仍会保留，未填写则改用 CDN widget 的默认求解器）；显式填写 `widget_url` 后只从该地址加载，加载失败会直接提示。配置完成后可点击控制台的「测试」按钮，使用当前表单配置（无需先保存）打开验证弹窗并验证一次性 token；测试不会保存配置，也不会影响安全防护计数或自动封禁。

验证框会优先加载 Cap 服务端 `/assets/widget.js` 及 `/assets/cap_wasm_bg.wasm`、`/assets/hashwx.wasm`，兼容 Cap 4 的资源布局；若服务端未提供资源，则回退到固定版本的 jsDelivr widget。可在 Cap 控制台固定 widget / WASM 版本。Cap 提高自动化请求的成本，但不能保证访问者是真人，请按需保留 Artalk 的限流和评论审核。

如果为 Artalk 响应配置了严格的 CSP，验证码页面（`/api/v2/captcha/`）也需要放行：`script-src` 允许 Cap 服务地址、`https://cdn.jsdelivr.net` 以及自定义 JS / WASM / HashWX 资源地址（同时允许页面内联脚本，或对验证码页面单独配置策略），`connect-src` 允许 Cap 服务地址及自定义资源地址，并加入 `'wasm-unsafe-eval'` 以加载 WebAssembly。建议开启 Cap 的「Serve widget files from this server」使用自建资源，减少对 CDN 的依赖。
