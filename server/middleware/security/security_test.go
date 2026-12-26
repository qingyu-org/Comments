package security_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/artalkjs/artalk/v2/internal/config"
	"github.com/artalkjs/artalk/v2/internal/core"
	"github.com/artalkjs/artalk/v2/internal/entity"
	coresecurity "github.com/artalkjs/artalk/v2/internal/security"
	"github.com/artalkjs/artalk/v2/server/middleware/security"
	"github.com/artalkjs/artalk/v2/test"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const guardTestIP = "203.0.113.50"

type guardEnv struct {
	app      *test.TestApp
	fiberApp *fiber.App
	svc      *core.SecurityService
}

// newGuardEnv 构造一个启用了安全防护的测试应用
func newGuardEnv(t *testing.T, configure func(conf *config.Config)) *guardEnv {
	t.Helper()

	app, err := test.NewTestApp()
	require.NoError(t, err)
	t.Cleanup(func() { _ = app.Cleanup() })

	conf := app.Conf()
	conf.Security.Enabled = true
	conf.Security.Action = config.SecurityActionReject
	conf.Captcha.Enabled = true
	conf.Captcha.CaptchaType = config.TypeImage
	if configure != nil {
		configure(conf)
	}
	app.SetConf(conf)

	svc, err := core.AppService[*core.SecurityService](app.App)
	require.NoError(t, err)
	require.NotNil(t, svc)
	svc.ApplyConfig()

	fiberApp := fiber.New(fiber.Config{ProxyHeader: "X-Forwarded-For"})
	fiberApp.Use(security.Guard(app.App))
	fiberApp.Post("/api/v2/comments", func(c *fiber.Ctx) error { return c.SendString("ok") })
	fiberApp.Get("/api/v2/comments", func(c *fiber.Ctx) error { return c.SendString("ok") })
	for _, path := range []string{
		"/api/v2/pages/pv",
		"/api/v2/pages/pv/",
		"/api/v2/pages/pv-anything",
		"/api/v2/pages/pv/extra",
		"/proxy/api/v2/pages/pv",
		"/foo/pages/pv",
	} {
		fiberApp.Post(path, func(c *fiber.Ctx) error { return c.SendString("ok") })
	}

	return &guardEnv{app: app, fiberApp: fiberApp, svc: svc}
}

func (e *guardEnv) post(t *testing.T, ip string) (*http.Response, map[string]any) {
	t.Helper()
	return e.postPath(t, ip, "/api/v2/comments")
}

func (e *guardEnv) postPath(t *testing.T, ip, path string) (*http.Response, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", ip)

	resp, err := e.fiberApp.Test(req, -1)
	require.NoError(t, err)
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	data := map[string]any{}
	if trimmed := strings.TrimSpace(string(body)); strings.HasPrefix(trimmed, "{") {
		require.NoError(t, json.Unmarshal(body, &data))
	}
	return resp, data
}

func TestGuardPassesUntilQuotaThenRejects(t *testing.T) {
	env := newGuardEnv(t, func(conf *config.Config) {
		conf.Security.RateLimit.IP = config.SecurityQuotaConf{Minute: 2}
	})

	for i := 0; i < 2; i++ {
		resp, _ := env.post(t, guardTestIP)
		require.Equal(t, http.StatusOK, resp.StatusCode, "request #%d", i+1)
	}

	resp, data := env.post(t, guardTestIP)
	assert.Equal(t, http.StatusTooManyRequests, resp.StatusCode)
	assert.Equal(t, true, data["rate_limited"])
	assert.NotEmpty(t, resp.Header.Get(fiber.HeaderRetryAfter))
	assert.NotZero(t, data["retry_after"])

	// 其他 IP 不受影响
	resp, _ = env.post(t, "203.0.113.51")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestGuardCaptchaAction(t *testing.T) {
	env := newGuardEnv(t, func(conf *config.Config) {
		conf.Security.Action = config.SecurityActionCaptcha
		conf.Security.RateLimit.IP = config.SecurityQuotaConf{Minute: 1}
	})

	resp, _ := env.post(t, guardTestIP)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	resp, data := env.post(t, guardTestIP)
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	assert.Equal(t, true, data["need_captcha"])
	assert.NotEmpty(t, data["img_data"], "the image captcha payload keeps the official widget contract")
}

func TestGuardRejectsBannedIP(t *testing.T) {
	env := newGuardEnv(t, func(conf *config.Config) {
		conf.Security.RateLimit.IP = config.SecurityQuotaConf{}
	})

	_, err := env.svc.BanIP(guardTestIP, "test ban", "", -1, 0, entity.IPBanSourceManual)
	require.NoError(t, err)

	resp, data := env.post(t, guardTestIP)
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	assert.Equal(t, true, data["ip_banned"])

	resp, _ = env.post(t, "203.0.113.51")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestGuardWhitelistBypassesEverything(t *testing.T) {
	env := newGuardEnv(t, func(conf *config.Config) {
		conf.Security.RateLimit.IP = config.SecurityQuotaConf{Minute: 1}
		conf.Security.Whitelist = []string{guardTestIP}
	})

	for i := 0; i < 5; i++ {
		resp, _ := env.post(t, guardTestIP)
		require.Equal(t, http.StatusOK, resp.StatusCode, "whitelisted ip should never be limited")
	}

	assert.Equal(t, 0, env.svc.Stats("").TrackedIPs, "whitelisted requests are not counted at all")
}

func TestGuardIgnoresReadRequests(t *testing.T) {
	env := newGuardEnv(t, func(conf *config.Config) {
		conf.Security.RateLimit.IP = config.SecurityQuotaConf{Minute: 1}
	})

	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/v2/comments", nil)
		req.Header.Set("X-Forwarded-For", guardTestIP)
		resp, err := env.fiberApp.Test(req, -1)
		require.NoError(t, err)
		resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
	}
}

func TestGuardDisabledPassesThrough(t *testing.T) {
	env := newGuardEnv(t, func(conf *config.Config) {
		conf.Security.Enabled = false
		conf.Security.RateLimit.IP = config.SecurityQuotaConf{Minute: 1}
	})

	for i := 0; i < 5; i++ {
		resp, _ := env.post(t, guardTestIP)
		require.Equal(t, http.StatusOK, resp.StatusCode)
	}
}

func TestGuardExcludedPath(t *testing.T) {
	env := newGuardEnv(t, func(conf *config.Config) {
		conf.Security.RateLimit.IP = config.SecurityQuotaConf{Minute: 1}
		conf.Security.ExcludePaths = []string{"/comments"}
	})

	for i := 0; i < 5; i++ {
		resp, _ := env.post(t, guardTestIP)
		require.Equal(t, http.StatusOK, resp.StatusCode)
	}
}

func TestGuardExcludesPageViewByDefault(t *testing.T) {
	env := newGuardEnv(t, func(conf *config.Config) {
		conf.Security.RateLimit.IP = config.SecurityQuotaConf{Minute: 1}
	})

	for _, path := range []string{"/api/v2/pages/pv", "/api/v2/pages/pv/"} {
		for i := 0; i < 5; i++ {
			resp, _ := env.postPath(t, guardTestIP, path)
			require.Equal(t, http.StatusOK, resp.StatusCode, "%s must not consume the write quota (attempt #%d)", path, i+1)
		}
	}

	// The same IP still has its full quota for real write requests.
	resp, _ := env.post(t, guardTestIP)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	resp, _ = env.post(t, guardTestIP)
	require.Equal(t, http.StatusTooManyRequests, resp.StatusCode)

	// Only the documented PV endpoint is built-in; lookalike paths still count.
	for i, tc := range []struct{ ip, path string }{
		{"203.0.113.71", "/api/v2/pages/pv-anything"},
		{"203.0.113.72", "/foo/pages/pv"},
		{"203.0.113.73", "/api/v2/pages/pv/extra"},
		{"203.0.113.74", "/proxy/api/v2/pages/pv"},
	} {
		resp, _ := env.postPath(t, tc.ip, tc.path)
		require.Equal(t, http.StatusOK, resp.StatusCode, "%s first request", tc.path)
		resp, _ = env.postPath(t, tc.ip, tc.path)
		assert.Equal(t, http.StatusTooManyRequests, resp.StatusCode, "path #%d (%s) must not be exempt by default", i+1, tc.path)
	}
}

func TestGuardGlobalLimitRejectsWithoutCaptchaOrBan(t *testing.T) {
	env := newGuardEnv(t, func(conf *config.Config) {
		conf.Security.Action = config.SecurityActionCaptcha
		conf.Security.RateLimit.IP = config.SecurityQuotaConf{Minute: 100}
		conf.Security.RateLimit.Global = config.SecurityQuotaConf{Minute: 2}
		conf.Security.AutoBan = config.SecurityAutoBanConf{
			Enabled: true, Threshold: 2, Window: 3600, Duration: 3600,
		}
	})

	resp, _ := env.post(t, "203.0.113.61")
	require.Equal(t, http.StatusOK, resp.StatusCode)
	resp, _ = env.post(t, "203.0.113.62")
	require.Equal(t, http.StatusOK, resp.StatusCode)

	// Global quota is now exceeded. Every further IP gets a plain 429 and is
	// neither challenged nor counted toward an auto-ban.
	for i := 0; i < 4; i++ {
		resp, data := env.post(t, "203.0.113.63")
		require.Equal(t, http.StatusTooManyRequests, resp.StatusCode, "attempt #%d", i+1)
		assert.Equal(t, true, data["rate_limited"])
		assert.NotContains(t, data, "need_captcha")
		assert.NotContains(t, data, "ip_banned")
	}
	assert.Equal(t, 0, env.svc.Stats("").ActiveBans, "global limits must not ban individual IPs")
}

func TestGuardSimultaneousIPAndGlobalLimitRejectsAsGlobal(t *testing.T) {
	for _, action := range []string{config.SecurityActionCaptcha, config.SecurityActionBan} {
		t.Run(action, func(t *testing.T) {
			env := newGuardEnv(t, func(conf *config.Config) {
				conf.Security.Action = action
				conf.Security.RateLimit.IP = config.SecurityQuotaConf{Minute: 1}
				conf.Security.RateLimit.Global = config.SecurityQuotaConf{Minute: 1}
				conf.Security.AutoBan = config.SecurityAutoBanConf{
					Enabled: true, Threshold: 2, Window: 3600, Duration: 3600,
				}
			})

			resp, _ := env.post(t, guardTestIP)
			require.Equal(t, http.StatusOK, resp.StatusCode)

			var retryAfter string
			for i := 0; i < 4; i++ {
				resp, data := env.post(t, guardTestIP)
				require.Equal(t, http.StatusTooManyRequests, resp.StatusCode, "attempt #%d", i+1)
				assert.Equal(t, true, data["rate_limited"])
				assert.NotContains(t, data, "need_captcha")
				assert.NotContains(t, data, "ip_banned")
				retry, ok := data["retry_after"].(float64)
				require.True(t, ok, "retry_after should be present")
				assert.Positive(t, int(retry))
				retryAfter = resp.Header.Get(fiber.HeaderRetryAfter)
				assert.Equal(t, strconv.Itoa(int(retry)), retryAfter)
			}
			assert.NotEmpty(t, retryAfter)

			stats := env.svc.Stats(guardTestIP)
			assert.Equal(t, 0, stats.ActiveBans, "a global trip must not ban the IP")
			require.NotNil(t, stats.IP)
			assert.Equal(t, 0, stats.IP.ViolationNum, "a global trip must not count toward auto-ban")

			var events []entity.SecurityEvent
			require.NoError(t, env.app.Dao().DB().
				Where("kind = ?", string(entity.SecurityEventKindRateLimit)).
				Find(&events).Error)
			require.NotEmpty(t, events)
			for _, evt := range events {
				assert.Equal(t, coresecurity.ScopeGlobal, evt.Scope)
				assert.Equal(t, config.SecurityActionReject, evt.Action)
				assert.True(t, evt.Blocked)
			}
		})
	}
}

func TestGuardAutoBansRepeatedIPLimit(t *testing.T) {
	env := newGuardEnv(t, func(conf *config.Config) {
		conf.Security.Action = config.SecurityActionCaptcha
		conf.Security.RateLimit.IP = config.SecurityQuotaConf{Minute: 1}
		conf.Security.AutoBan = config.SecurityAutoBanConf{
			Enabled: true, Threshold: 2, Window: 3600, Duration: 3600,
		}
	})

	resp, _ := env.post(t, guardTestIP)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	resp, data := env.post(t, guardTestIP)
	require.Equal(t, http.StatusForbidden, resp.StatusCode)
	assert.Equal(t, true, data["need_captcha"])
	resp, data = env.post(t, guardTestIP)
	require.Equal(t, http.StatusForbidden, resp.StatusCode)
	assert.Equal(t, true, data["need_captcha"])
	resp, data = env.post(t, guardTestIP)
	require.Equal(t, http.StatusForbidden, resp.StatusCode)
	assert.Equal(t, true, data["ip_banned"])
}

// 代理头只在可信来源发来时作数：否则任何客户端都能给自己换一个源 IP，
// 换个 X-Forwarded-For 就跳出限频桶、绕过封禁。
func TestGuardOnlyTrustsProxyHeaderFromTrustedPeer(t *testing.T) {
	env := newGuardEnv(t, func(conf *config.Config) {
		conf.Security.RateLimit.IP = config.SecurityQuotaConf{Minute: 1}
	})

	newApp := func(trustedProxies []string) *fiber.App {
		fb := fiber.New(fiber.Config{
			ProxyHeader:             "X-Forwarded-For",
			EnableTrustedProxyCheck: true,
			TrustedProxies:          trustedProxies,
		})
		fb.Use(security.Guard(env.app.App))
		fb.Post("/api/v2/comments", func(c *fiber.Ctx) error { return c.SendString("ok") })
		return fb
	}

	post := func(fb *fiber.App, forwardedFor string) int {
		req := httptest.NewRequest(http.MethodPost, "/api/v2/comments", strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-For", forwardedFor)
		resp, err := fb.Test(req, -1)
		require.NoError(t, err)
		defer resp.Body.Close()
		return resp.StatusCode
	}

	// 对端不是可信代理：伪造的 IP 一律不作数，两次请求落在同一个计数桶里
	untrusted := newApp([]string{"10.9.9.9"})
	assert.Equal(t, http.StatusOK, post(untrusted, "198.51.100.1"))
	assert.Equal(t, http.StatusTooManyRequests, post(untrusted, "198.51.100.2"))

	// 对端可信（测试连接的对端地址是 0.0.0.0）：代理头开始生效，两个 IP 各自分开计数
	trusted := newApp([]string{"0.0.0.0"})
	assert.Equal(t, http.StatusOK, post(trusted, "198.51.100.1"))
	assert.Equal(t, http.StatusOK, post(trusted, "198.51.100.2"))
}
