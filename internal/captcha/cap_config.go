package captcha

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/artalkjs/artalk/v2/internal/config"
)

// Cap 官方 widget 的固定版本，用于 Cap 服务端未提供本地资源时的回退
const DefaultCapWidgetCDNURL = "https://cdn.jsdelivr.net/npm/cap-widget@0.1.69"

// CapAssetURLs 是验证码 iframe 实际使用的资源地址
type CapAssetURLs struct {
	WidgetURL         string // 实际加载的 widget JS
	WidgetFallbackURL string // 仅当 widget_url 留空时回退到 CDN；为空表示不回退
	WasmURL           string // CAP_CUSTOM_WASM_URL
	HashWXURL         string // CAP_CUSTOM_HASHWX_URL
	// 回退到 CDN widget 时使用的求解器地址：只保留用户显式填写的值；
	// 未填写时清空，使 CDN widget 使用与其版本匹配的默认 WASM。
	FallbackWasmURL   string
	FallbackHashWXURL string
}

// NormalizeCapJSConf 规整 Cap 配置并校验可选的自定义资源地址。
//
// 自定义资源地址允许 http(s) URL 或以单个 / 开头的站内绝对路径，
// 拒绝 javascript:、data:、协议相对地址等会被注入到页面中的值。
func NormalizeCapJSConf(conf config.CapJSConf) (config.CapJSConf, error) {
	conf.KeyID = strings.TrimSpace(conf.KeyID)
	conf.SecretKey = strings.TrimSpace(conf.SecretKey)
	conf.APIEndpoint = strings.TrimSpace(conf.APIEndpoint)

	var err error
	if conf.WidgetURL, err = normalizeCapAssetURL("widget_url", conf.WidgetURL); err != nil {
		return config.CapJSConf{}, err
	}
	if conf.WasmURL, err = normalizeCapAssetURL("wasm_url", conf.WasmURL); err != nil {
		return config.CapJSConf{}, err
	}
	if conf.HashWXURL, err = normalizeCapAssetURL("hashwx_url", conf.HashWXURL); err != nil {
		return config.CapJSConf{}, err
	}
	return conf, nil
}

func normalizeCapAssetURL(field, raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	invalid := fmt.Errorf("invalid cap %s: use an http(s) URL or a path starting with /", field)
	if strings.ContainsAny(raw, "\r\n\t") {
		return "", invalid
	}
	if strings.HasPrefix(raw, "/") {
		if strings.HasPrefix(raw, "//") {
			return "", invalid
		}
		u, err := url.Parse(raw)
		if err != nil || u.IsAbs() || u.Host != "" || u.User != nil {
			return "", invalid
		}
		return raw, nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return "", invalid
	}
	return raw, nil
}

// ResolveCapAssetURLs 根据 Cap 配置和 API 地址解析实际资源地址。
func ResolveCapAssetURLs(conf config.CapJSConf, baseURL string) (CapAssetURLs, error) {
	normalized, err := NormalizeCapJSConf(conf)
	if err != nil {
		return CapAssetURLs{}, err
	}
	baseURL = strings.TrimRight(baseURL, "/")
	urls := CapAssetURLs{
		WidgetURL:         normalized.WidgetURL,
		WidgetFallbackURL: DefaultCapWidgetCDNURL,
		WasmURL:           normalized.WasmURL,
		HashWXURL:         normalized.HashWXURL,
		FallbackWasmURL:   normalized.WasmURL,
		FallbackHashWXURL: normalized.HashWXURL,
	}
	// 只有未填写自定义 JS 地址（自动模式）时才回退到固定版本 CDN。
	if urls.WidgetURL == "" {
		urls.WidgetURL = baseURL + "/assets/widget.js"
	} else {
		urls.WidgetFallbackURL = ""
	}
	if urls.WasmURL == "" {
		urls.WasmURL = baseURL + "/assets/cap_wasm_bg.wasm"
	}
	if urls.HashWXURL == "" {
		urls.HashWXURL = baseURL + "/assets/hashwx.wasm"
	}
	return urls, nil
}
