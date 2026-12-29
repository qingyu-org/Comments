package handler

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/artalkjs/artalk/v2/internal/captcha"
	"github.com/artalkjs/artalk/v2/internal/config"
	"github.com/artalkjs/artalk/v2/internal/core"
	"github.com/artalkjs/artalk/v2/internal/i18n"
	"github.com/artalkjs/artalk/v2/server/common"
	"github.com/gofiber/fiber/v2"
)

const (
	capTestSessionTTL     = 10 * time.Minute
	capTestMaxSessions    = 64
	capTestMaxAttempts    = 20
	capTestExpiredMessage = "Captcha test session expired. Please start a new test from the console."
)

type capTestSession struct {
	conf      config.CapJSConf
	origin    string
	createdAt time.Time
	expiresAt time.Time
	attempts  int
}

type capTestSessionStore struct {
	mu       sync.Mutex
	sessions map[string]*capTestSession
}

var capTestStore = &capTestSessionStore{sessions: map[string]*capTestSession{}}

func (s *capTestSessionStore) create(conf config.CapJSConf, origin string) (string, time.Time, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", time.Time{}, err
	}
	id := hex.EncodeToString(raw)
	now := time.Now()
	expiresAt := now.Add(capTestSessionTTL)

	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleanupLocked(now)
	if len(s.sessions) >= capTestMaxSessions {
		var oldestID string
		var oldest time.Time
		for key, item := range s.sessions {
			if oldestID == "" || item.createdAt.Before(oldest) {
				oldestID = key
				oldest = item.createdAt
			}
		}
		delete(s.sessions, oldestID)
	}
	s.sessions[id] = &capTestSession{conf: conf, origin: origin, createdAt: now, expiresAt: expiresAt}
	return id, expiresAt, nil
}

func (s *capTestSessionStore) get(id string) (capTestSession, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleanupLocked(time.Now())
	item, ok := s.sessions[id]
	if !ok {
		return capTestSession{}, false
	}
	return *item, true
}

func (s *capTestSessionStore) consumeAttempt(id string) (capTestSession, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleanupLocked(time.Now())
	item, ok := s.sessions[id]
	if !ok {
		return capTestSession{}, fiber.StatusNotFound
	}
	if item.attempts >= capTestMaxAttempts {
		return capTestSession{}, fiber.StatusTooManyRequests
	}
	item.attempts++
	return *item, 0
}

func (s *capTestSessionStore) cleanupLocked(now time.Time) {
	for id, item := range s.sessions {
		if !item.expiresAt.After(now) {
			delete(s.sessions, id)
		}
	}
}

// CaptchaTest 注册管理员验证码测试接口。
//
// 测试使用请求中携带的当前表单配置，不写入数据库、不修改运行配置，也不计入
// 限频或自动封禁；预览页仅持有随机短时 ID，真正的 token 校验仍由管理员接口完成。
func CaptchaTest(app *core.App, router fiber.Router) {
	router.Post("/captcha/test", common.AdminGuard(app, captchaTestCreate))
	router.Get("/captcha/test/:id", captchaTestPage)
	router.Post("/captcha/test/:id/verify", common.AdminGuard(app, captchaTestVerify))
}

type ParamsCaptchaTestCreate struct {
	CapJS  SecurityCapJSConfig `json:"capjs"`
	Origin string              `json:"origin" validate:"optional"`
}

type ResponseCaptchaTestCreate struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	ExpiresAt int64  `json:"expires_at"`
}

func captchaTestCreate(c *fiber.Ctx) error {
	var p ParamsCaptchaTestCreate
	if isOK, resp := common.ParamsDecode(c, &p); !isOK {
		return resp
	}

	conf, err := captcha.NormalizeCapJSConf(config.CapJSConf{
		KeyID:       p.CapJS.KeyID,
		SecretKey:   p.CapJS.SecretKey,
		APIEndpoint: p.CapJS.APIEndpoint,
		WidgetURL:   p.CapJS.WidgetURL,
		WasmURL:     p.CapJS.WasmURL,
		HashWXURL:   p.CapJS.HashWXURL,
	})
	if err != nil {
		return common.RespError(c, fiber.StatusBadRequest, err.Error())
	}
	origin, err := normalizeCapTestOrigin(p.Origin)
	if err != nil {
		return common.RespError(c, fiber.StatusBadRequest, err.Error())
	}

	checker := captcha.NewCapJSChecker(&conf, &captcha.User{})
	if err := checker.Validate(); err != nil {
		return common.RespError(c, fiber.StatusBadRequest, err.Error())
	}

	id, expiresAt, err := capTestStore.create(conf, origin)
	if err != nil {
		return common.RespError(c, fiber.StatusInternalServerError, "create captcha test session failed")
	}
	return common.RespData(c, ResponseCaptchaTestCreate{
		ID:        id,
		URL:       "/api/v2/captcha/test/" + id,
		ExpiresAt: expiresAt.Unix(),
	})
}

func captchaTestPage(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	session, ok := capTestStore.get(id)
	if !ok {
		return captchaTestPageError(c, fiber.StatusNotFound, capTestExpiredMessage)
	}

	conf := session.conf
	checker := captcha.NewCapJSChecker(&conf, &captcha.User{})
	page, err := checker.Render(captcha.CapFrameOptions{
		Test:         true,
		TestID:       id,
		ParentOrigin: session.origin,
	})
	if err != nil {
		return captchaTestPageError(c, fiber.StatusInternalServerError, "Captcha test page failed to load.")
	}

	c.Set(fiber.HeaderCacheControl, "no-store, max-age=0")
	c.Set("Referrer-Policy", "no-referrer")
	c.Set("X-Content-Type-Options", "nosniff")
	c.Type("html")
	return c.Send(page)
}

func captchaTestPageError(c *fiber.Ctx, status int, message string) error {
	c.Set(fiber.HeaderCacheControl, "no-store, max-age=0")
	c.Set("Referrer-Policy", "no-referrer")
	c.Set("X-Content-Type-Options", "nosniff")
	c.Type("html")
	body := "<!doctype html><html><head><meta charset=\"utf-8\"><title>Cap</title></head>" +
		"<body style=\"margin:0;min-height:100vh;display:flex;align-items:center;justify-content:center;font:14px sans-serif;text-align:center\">" +
		"<p>" + message + "</p></body></html>"
	return c.Status(status).SendString(body)
}

type ParamsCaptchaTestVerify struct {
	Value string `json:"value" validate:"required"`
}

func captchaTestVerify(c *fiber.Ctx) error {
	var p ParamsCaptchaTestVerify
	if isOK, resp := common.ParamsDecode(c, &p); !isOK {
		return resp
	}

	id := strings.TrimSpace(c.Params("id"))
	session, status := capTestStore.consumeAttempt(id)
	switch status {
	case fiber.StatusNotFound:
		return common.RespError(c, fiber.StatusNotFound, capTestExpiredMessage)
	case fiber.StatusTooManyRequests:
		return common.RespError(c, fiber.StatusTooManyRequests, "Too many captcha test attempts. Please start a new test.")
	}

	conf := session.conf
	checker := captcha.NewCapJSChecker(&conf, &captcha.User{})
	pass, err := checker.Check(p.Value)
	if err != nil || !pass {
		detail := "Verification failed"
		if err != nil {
			detail = err.Error()
		}
		return common.RespError(c, fiber.StatusForbidden, i18n.T("Verification failed"), common.Map{"detail": detail})
	}
	return common.RespSuccess(c)
}

func normalizeCapTestOrigin(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil ||
		(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("invalid captcha test origin")
	}
	return u.Scheme + "://" + u.Host, nil
}
