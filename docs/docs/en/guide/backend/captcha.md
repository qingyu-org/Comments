# Captcha

Artalk comes with a built-in image captcha feature, allowing you to configure operation frequency limits that activate the captcha when exceeded.

Additionally, you can integrate various verification service providers to gain diversified verification functionality.

Currently, Artalk supports: Turnstile, reCAPTCHA, hCaptcha, Geetest, and Cap.

You can modify these settings in the [Dashboard](../frontend/sidebar.md#Settings) or via the [configuration file](./config.md) or [environment variables](../env.md#captcha).

## Configuration File

The full `site.captcha` configuration is as follows:

```yaml
site:
  # Captcha
  captcha:
    enabled: true # Master switch
    always: false # Always require captcha
    captcha_type: image # Type of captcha
    action_limit: 3 # Number of actions required to activate captcha
    action_reset: 60 # Timeout to reset action counter (unit: s, set to -1 to never reset)
    # Turnstile
    # (https://www.cloudflare.com/products/turnstile/)
    turnstile:
      site_key: ''
      secret_key: ''
    # reCAPTCHA
    # (https://www.google.com/recaptcha/about/)
    recaptcha:
      site_key: ''
      secret_key: ''
    # hCaptcha (https://www.hcaptcha.com/)
    hcaptcha:
      site_key: ''
      secret_key: ''
    # Geetest (https://www.geetest.com)
    geetest:
      captcha_id: ''
      captcha_key: ''
    # Cap (https://github.com/tiagozip/cap)
    capjs:
      key_id: ''
      secret_key: ''
      api_endpoint: ''
```

- **always**: When set to `true`, captcha is always required.
- **captcha_type**: Type of captcha, options include: `image`, `turnstile`, `recaptcha`, `hcaptcha`, `geetest`, `capjs`.
- **action_limit**: The number of actions required to activate the captcha.
- **action_reset**: When the time exceeds this value, the action counter resets. Unit is seconds; set to `-1` to never reset.

Note: When `always` is enabled, `action_limit` and `action_reset` configurations are ignored.

## Configuration Examples

### Example 1

Within a 60-second time frame, if the number of actions exceeds 3, captcha will be required:

```yaml
site:
  captcha:
    action_limit: 3
    action_reset: 60
```

The counter will automatically reset after 60 seconds, allowing for 3 more actions without requiring a captcha.

### Example 2

Regardless of the time frame, if the number of actions from an IP address exceeds 5, captcha will be required:

```yaml
site:
  captcha:
    action_limit: 5
    action_reset: -1
```

### Example 3

Always require captcha, regardless of the number of actions:

```yaml
site:
  captcha:
    always: true
```

## Definition of Actions

Each "comment, vote, image upload, password verification" by an IP address counts as an "action."

## Turnstile

[Turnstile](https://www.cloudflare.com/zh-cn/products/turnstile/) is a verification service from Cloudflare. You can obtain the `site_key` and `secret_key` from the CF dashboard, then fill in these keys in the Artalk settings and change `captcha_type` to `turnstile`.

Illustrations:

<img src="/images/captcha/cf-turnstile-1.png" width="400px">

<img src="/images/captcha/cf-turnstile-2.png" width="400px">

Corresponding configuration file:

```yaml
site:
  captcha:
    # Omit other configurations...
    captcha_type: turnstile
    turnstile:
      site_key: ''
      secret_key: ''
```

## reCAPTCHA

[reCAPTCHA](https://developers.google.com/recaptcha) is a verification service from Google, and Artalk supports reCAPTCHA v3. You can obtain the `site_key` and `secret_key` from the Google developer dashboard, then fill in these keys in the Artalk settings and change `captcha_type` to `recaptcha`.

Corresponding configuration file:

```yaml
site:
  captcha:
    # Omit other configurations...
    captcha_type: recaptcha
    recaptcha:
      site_key: ''
      secret_key: ''
```

Note: Accessing Google APIs from within China may require configuring a system proxy.

Google provides test keys for reCAPTCHA: [see here](https://developers.google.com/recaptcha/docs/faq?hl=en#id-like-to-run-automated-tests-with-recaptcha.-what-should-i-do).

## hCaptcha

[hCaptcha](https://www.hcaptcha.com/) is a verification service. You can obtain the `site_key` and `secret_key` from its official website, then fill in these keys in the Artalk settings and change `captcha_type` to `hcaptcha`.

Corresponding configuration file:

```yaml
site:
  captcha:
    # Omit other configurations...
    captcha_type: hcaptcha
    hcaptcha:
      site_key: ''
      secret_key: ''
```

hCaptcha provides test keys: [see here](https://docs.hcaptcha.com/#integration-testing-test-keys).

## Geetest

Artalk supports integrating [Geetest](https://www.geetest.com/adaptive-captcha) for advanced behavior verification.

First, register an account on the Geetest website to obtain the `captcha_id` and `captcha_key`, then modify the configuration in the Artalk settings and change `captcha_type` to `geetest`.

Corresponding configuration file:

```yaml
site:
  captcha:
    # Omit other configurations...
    captcha_type: geetest
    geetest:
      captcha_id: ''
      captcha_key: ''
```

## Cap

[Cap](https://github.com/tiagozip/cap) (docs: [trycap.dev](https://trycap.dev/)) is a self-hosted verification service. Artalk connects to a Cap server (capd) and checks each token on the server.

1. Deploy capd (for example the `tiago2/cap:4` Docker image) with Valkey/Redis as described by Cap, then create a site key in the Cap dashboard.
2. In the Cap dashboard, open **Instance settings → Widget files** and enable **Serve widget files from this server** so Cap serves `widget.js` and the WebAssembly files (Cap 3 can also use the `ENABLE_ASSETS_SERVER=true` environment variable). If this is off, the Artalk captcha frame falls back to the pinned jsDelivr widget.
3. In the Artalk console, open **Site config → Captcha**, choose Cap and fill in the fields below, or edit the config file directly:

```yaml
site:
  captcha:
    captcha_type: capjs
    capjs:
      key_id: 'YOUR_SITE_KEY'
      secret_key: 'YOUR_SITE_SECRET'
      api_endpoint: 'https://cap.example.com'
      widget_url: '' # optional; defaults to {api_endpoint}/assets/widget.js
      wasm_url: '' # optional; defaults to {api_endpoint}/assets/cap_wasm_bg.wasm
      hashwx_url: '' # optional; defaults to {api_endpoint}/assets/hashwx.wasm
```

`key_id` is the Cap site key and `secret_key` is that site's secret key (usually starting with `sk-`; it is not `ADMIN_KEY`). Use the Cap server URL for `api_endpoint`, without the site key or `/siteverify` path. Both the browser and Artalk must reach this URL. Use HTTPS when Artalk uses HTTPS. Keep the secret key on the server. If you restrict origins in Cap, allow the Artalk server origin that hosts the verification frame.

`widget_url`, `wasm_url` and `hashwx_url` are the captcha JS, WASM solver and HashWX solver URLs. All three are editable in the console and default to `{api_endpoint}/assets/...` when left empty. They accept `http(s)://` URLs or root-relative paths starting with `/`. When `widget_url` is empty and the Cap server does not serve widget files, the frame falls back to a pinned jsDelivr widget build (explicit WASM / HashWX URLs are kept; empty ones use the CDN widget's built-in solvers); when `widget_url` is set explicitly, only that URL is loaded and a load failure is shown directly. After configuring, click **Test** in the console to open a preview using the current form values (no need to save first) and verify a one-time token. Testing does not save configuration or affect security counters or auto-ban rules.

The frame loads `/assets/widget.js`, `/assets/cap_wasm_bg.wasm` and `/assets/hashwx.wasm` from your Cap server first, matching Cap 4's asset layout; if those files are unavailable it falls back to a pinned jsDelivr widget build. You can pin widget and WASM versions in the Cap dashboard. Cap adds work for automated clients but does not guarantee a visitor is human; keep Artalk's rate limits and moderation enabled as needed.

If you enforce a strict CSP on Artalk responses, the captcha page (`/api/v2/captcha/`) also needs to allow: the Cap server, `https://cdn.jsdelivr.net`, and any custom JS / WASM / HashWX asset origins in `script-src` (plus the page's inline script, or a separate policy for the captcha page), the Cap server and custom asset origins in `connect-src`, and `'wasm-unsafe-eval'` for WebAssembly. Enabling **Serve widget files from this server** in Cap is recommended so the frame uses your own assets and avoids the CDN fallback.
