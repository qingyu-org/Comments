package config

// 验证码配置
//
// 这一段同时被「安全防护」和「站点配置」使用：安全防护决定超限后是否要求
// 验证码，站点配置负责选择服务商并填写密钥。YAML 中位于 `site.captcha`，
// 旧版的顶层 `captcha` 会在迁移时移入。
type CaptchaConf struct {
	Enabled     bool          `koanf:"enabled" json:"enabled"` // 总开关
	Always      bool          `koanf:"always" json:"always"`
	CaptchaType CaptchaType   `koanf:"captcha_type" json:"captcha_type"`
	ActionReset int           `koanf:"action_reset" json:"action_reset"`
	ActionLimit int           `koanf:"action_limit" json:"action_limit"`
	Turnstile   TurnstileConf `koanf:"turnstile" json:"turnstile"`
	ReCaptcha   ReCaptchaConf `koanf:"recaptcha" json:"recaptcha"`
	HCaptcha    HCaptchaConf  `koanf:"hcaptcha" json:"hcaptcha"`
	Geetest     GeetestConf   `koanf:"geetest" json:"geetest"`
	CapJS       CapJSConf     `koanf:"capjs" json:"capjs"`
}

type CaptchaType string

const (
	TypeImage     CaptchaType = "image"
	TypeTurnstile CaptchaType = "turnstile"
	TypeReCaptcha CaptchaType = "recaptcha"
	TypeHCaptcha  CaptchaType = "hcaptcha"
	TypeGeetest   CaptchaType = "geetest"
	TypeCapJS     CaptchaType = "capjs"
)

// CaptchaProviderConf 是 site_key / secret_key 形式的验证码服务商配置。
// Turnstile、reCAPTCHA、hCaptcha 的字段完全相同，共用这一份定义。
type CaptchaProviderConf struct {
	SiteKey   string `koanf:"site_key" json:"site_key"`
	SecretKey string `koanf:"secret_key" json:"secret_key"`
}

// 保留原有类型名，避免调用方和测试被迫跟着改。
type (
	TurnstileConf = CaptchaProviderConf
	ReCaptchaConf = CaptchaProviderConf
	HCaptchaConf  = CaptchaProviderConf
)

type GeetestConf struct {
	Enabled    bool   `koanf:"enabled" json:"-"` // @deprecated 已废弃 (请使用 captcha.captcha_type)
	CaptchaID  string `koanf:"captcha_id" json:"captcha_id"`
	CaptchaKey string `koanf:"captcha_key" json:"captcha_key"`
}

type CapJSConf struct {
	KeyID       string `koanf:"key_id" json:"key_id"`
	SecretKey   string `koanf:"secret_key" json:"secret_key"`
	APIEndpoint string `koanf:"api_endpoint" json:"api_endpoint"`
	// 可选：自定义资源地址，留空使用 APIEndpoint 下的 /assets/... 默认资源
	WidgetURL string `koanf:"widget_url" json:"widget_url"`
	WasmURL   string `koanf:"wasm_url" json:"wasm_url"`
	HashWXURL string `koanf:"hashwx_url" json:"hashwx_url"`
}
