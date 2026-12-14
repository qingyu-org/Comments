package config

type AuthEmailConf struct {
	Enabled       bool   `koanf:"enabled" json:"enabled"`
	Label         string `koanf:"label" json:"label"`
	VerifySubject string `koanf:"verify_subject" json:"verify_subject"`
	VerifyTpl     string `koanf:"verify_tpl" json:"verify_tpl"`
}

// OAuthClientConf 是标准 OAuth 服务商共用的三项配置。
type OAuthClientConf struct {
	Enabled      bool   `koanf:"enabled" json:"enabled"`
	ClientID     string `koanf:"client_id" json:"client_id"`
	ClientSecret string `koanf:"client_secret" json:"client_secret"`
}

// 带自定义服务地址的 OAuth 服务商（Gitea）。
type GiteaOAuthConf struct {
	Enabled      bool   `koanf:"enabled" json:"enabled"`
	ClientID     string `koanf:"client_id" json:"client_id"`
	ClientSecret string `koanf:"client_secret" json:"client_secret"`
	SiteURL      string `koanf:"site_url" json:"site_url"`
}

// Auth0 需要额外的 domain。
type Auth0OAuthConf struct {
	Enabled      bool   `koanf:"enabled" json:"enabled"`
	ClientID     string `koanf:"client_id" json:"client_id"`
	ClientSecret string `koanf:"client_secret" json:"client_secret"`
	Domain       string `koanf:"domain" json:"domain"`
}

// Okta 需要额外的 issuer。
type OktaOAuthConf struct {
	Enabled      bool   `koanf:"enabled" json:"enabled"`
	ClientID     string `koanf:"client_id" json:"client_id"`
	ClientSecret string `koanf:"client_secret" json:"client_secret"`
	Issuer       string `koanf:"issuer" json:"issuer"`
}

// Steam 只使用一个 API Key。
type SteamAuthConf struct {
	Enabled bool   `koanf:"enabled" json:"enabled"`
	ApiKey  string `koanf:"api_key" json:"api_key"`
}

type AuthGenericOAuthConf struct {
	Enabled      bool     `koanf:"enabled" json:"enabled"`
	Label        string   `koanf:"label" json:"label"`
	ClientID     string   `koanf:"client_id" json:"client_id"`
	ClientSecret string   `koanf:"client_secret" json:"client_secret"`
	AuthorizeURL string   `koanf:"authorize_url" json:"authorize_url"`
	TokenURL     string   `koanf:"token_url" json:"token_url"`
	UserInfoURL  string   `koanf:"user_info_url" json:"user_info_url"`
	Scopes       []string `koanf:"scopes" json:"scopes"`
}

// DefaultLoginTimeout 是登录有效时长的默认值（秒），与后台设置项
// auth.login_timeout 的默认值保持一致。签发的 JWT 始终带有 exp，
// 因此 0 或负数会让 token 一签发就已过期。
const DefaultLoginTimeout = 259200 // 3 天

type AuthConf struct {
	// 登录与账号参数（文件中位于 auth 段）。运行时的扁平字段
	// Config.LoginTimeout / Config.AdminUsers 由 FileConfig.toConfig 同步。
	LoginTimeout int             `koanf:"login_timeout" json:"login_timeout"`
	AdminUsers   []AdminUserConf `koanf:"admin_users" json:"admin_users"`

	Enabled   bool          `koanf:"enabled" json:"enabled"`
	Anonymous bool          `koanf:"anonymous" json:"anonymous"`
	Callback  string        `koanf:"callback" json:"callback"`
	Email     AuthEmailConf `koanf:"email" json:"email"`

	Github    OAuthClientConf      `koanf:"github" json:"github"`
	Gitlab    OAuthClientConf      `koanf:"gitlab" json:"gitlab"`
	Gitea     GiteaOAuthConf       `koanf:"gitea" json:"gitea"`
	Google    OAuthClientConf      `koanf:"google" json:"google"`
	Mastodon  OAuthClientConf      `koanf:"mastodon" json:"mastodon"`
	Twitter   OAuthClientConf      `koanf:"twitter" json:"twitter"`
	Facebook  OAuthClientConf      `koanf:"facebook" json:"facebook"`
	Discord   OAuthClientConf      `koanf:"discord" json:"discord"`
	Steam     SteamAuthConf        `koanf:"steam" json:"steam"`
	Apple     OAuthClientConf      `koanf:"apple" json:"apple"`
	Microsoft OAuthClientConf      `koanf:"microsoft" json:"microsoft"`
	Wechat    OAuthClientConf      `koanf:"wechat" json:"wechat"`
	Tiktok    OAuthClientConf      `koanf:"tiktok" json:"tiktok"`
	Slack     OAuthClientConf      `koanf:"slack" json:"slack"`
	Line      OAuthClientConf      `koanf:"line" json:"line"`
	Patreon   OAuthClientConf      `koanf:"patreon" json:"patreon"`
	Auth0     Auth0OAuthConf       `koanf:"auth0" json:"auth0"`
	Okta      OktaOAuthConf        `koanf:"okta" json:"okta"`
	Generic   AuthGenericOAuthConf `koanf:"generic" json:"generic"`

	// Token exchange — accept an access token from an external OIDC IdP
	// (verified via that IdP's /userinfo) and issue an Artalk JWT for the
	// matching user. Lets a surrounding application that already runs OIDC
	// (e.g. an Auth0 SPA) drive Artalk sign-in without showing Artalk's
	// own popup login.
	SSO AuthSSOConf `koanf:"sso" json:"sso"`
}

type AuthSSOConf struct {
	Enabled bool `koanf:"enabled" json:"enabled"`
	// Issuer is the OIDC issuer URL — e.g. "tenant.auth0.com" or
	// "https://tenant.auth0.com". /userinfo is called against this host.
	Issuer string `koanf:"issuer" json:"issuer"`
}
