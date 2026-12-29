package handler_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/artalkjs/artalk/v2/internal/config"
	"github.com/artalkjs/artalk/v2/server/common"
	"github.com/artalkjs/artalk/v2/server/handler"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSecurityConfigSaveCapAssetURLs(t *testing.T) {
	confFile := copyExampleConfig(t)
	router, _, token := securityTestApp(t, confFile)

	payload := map[string]any{
		"captcha": map[string]any{
			"captcha_type": "capjs",
			"capjs": map[string]any{
				"key_id":       "site-id",
				"secret_key":   "site-secret",
				"api_endpoint": "https://cap.example/subpath/",
				"widget_url":   "https://static.example/cap/widget.js",
				"wasm_url":     "/assets/custom-cap.wasm",
				"hashwx_url":   "https://static.example/cap/hashwx.wasm",
			},
		},
	}
	resp, err := securityRequest(router, http.MethodPut, "/security/config", payload, token, "203.0.113.10")
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var body struct {
		Captcha struct {
			CapJS handler.SecurityCapJSConfig `json:"capjs"`
		} `json:"captcha"`
	}
	readJSON(t, resp, &body)
	assert.Equal(t, handler.SecurityCapJSConfig{
		KeyID:       "site-id",
		SecretKey:   "site-secret",
		APIEndpoint: "https://cap.example/subpath/",
		WidgetURL:   "https://static.example/cap/widget.js",
		WasmURL:     "/assets/custom-cap.wasm",
		HashWXURL:   "https://static.example/cap/hashwx.wasm",
	}, body.Captcha.CapJS)

	reloaded, err := config.NewFromFile(confFile)
	require.NoError(t, err)
	assert.Equal(t, body.Captcha.CapJS, handler.SecurityCapJSConfig{
		KeyID:       reloaded.Captcha.CapJS.KeyID,
		SecretKey:   reloaded.Captcha.CapJS.SecretKey,
		APIEndpoint: reloaded.Captcha.CapJS.APIEndpoint,
		WidgetURL:   reloaded.Captcha.CapJS.WidgetURL,
		WasmURL:     reloaded.Captcha.CapJS.WasmURL,
		HashWXURL:   reloaded.Captcha.CapJS.HashWXURL,
	})

	for _, invalid := range []string{
		"javascript:alert(1)",
		"data:text/javascript,alert(1)",
		"//evil.example/widget.js",
		"ftp://static.example/widget.js",
	} {
		bad := map[string]any{
			"captcha": map[string]any{
				"captcha_type": "capjs",
				"capjs": map[string]any{
					"key_id":       "site-id",
					"secret_key":   "site-secret",
					"api_endpoint": "https://cap.example",
					"widget_url":   invalid,
				},
			},
		}
		resp, err := securityRequest(router, http.MethodPut, "/security/config", bad, token, "203.0.113.10")
		require.NoError(t, err)
		resp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode, invalid)
	}
}

func TestCaptchaTestPreviewAndVerify(t *testing.T) {
	verifyCalls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		verifyCalls++
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/cap/site-id/siteverify", r.URL.Path)
		require.NoError(t, r.ParseForm())
		assert.Equal(t, "draft-secret", r.Form.Get("secret"))
		if r.Form.Get("response") == "valid-token" {
			_, _ = io.WriteString(w, `{"success":true}`)
			return
		}
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `{"success":false}`)
	}))
	defer upstream.Close()

	app, router := NewApiTestApp()
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	handler.Captcha(app.App, router.Group("/api/v2"))

	adminToken, err := common.LoginGetUserToken(app.Dao().FindUserByID(1000), app.Conf().AppKey, 60)
	require.NoError(t, err)

	capPayload := map[string]any{
		"capjs": map[string]any{
			"key_id":       "site-id",
			"secret_key":   "draft-secret",
			"api_endpoint": upstream.URL + "/cap",
			"widget_url":   "https://static.example/cap/widget.js",
			"wasm_url":     "https://static.example/cap/custom.wasm",
			"hashwx_url":   "https://static.example/cap/custom-hashwx.wasm",
		},
		"origin": "https://admin.example",
	}

	// Creating a preview session requires an administrator.
	resp, err := securityRequest(router, http.MethodPost, "/api/v2/captcha/test", capPayload, "", "203.0.113.20")
	require.NoError(t, err)
	resp.Body.Close()
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)

	resp, err = securityRequest(router, http.MethodPost, "/api/v2/captcha/test", capPayload, adminToken, "203.0.113.20")
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var session handler.ResponseCaptchaTestCreate
	readJSON(t, resp, &session)
	require.NotEmpty(t, session.ID)
	assert.Equal(t, "/api/v2/captcha/test/"+session.ID, session.URL)
	assert.Positive(t, session.ExpiresAt)

	// The preview page is served without the admin token, uses the draft values,
	// and never exposes the secret key.
	resp, err = securityRequest(router, http.MethodGet, session.URL, nil, "", "203.0.113.20")
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	page, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	require.NoError(t, err)
	pageText := strings.ReplaceAll(string(page), `\/`, `/`)
	assert.Contains(t, pageText, `https://static.example/cap/widget.js`)
	assert.Contains(t, pageText, `https://static.example/cap/custom.wasm`)
	assert.Contains(t, pageText, `https://static.example/cap/custom-hashwx.wasm`)
	assert.Contains(t, pageText, `https://admin.example`)
	assert.Contains(t, pageText, session.ID)
	assert.NotContains(t, pageText, "draft-secret")

	// Verification itself is administrator-only.
	verifyPath := "/api/v2/captcha/test/" + session.ID + "/verify"
	resp, err = securityRequest(router, http.MethodPost, verifyPath, map[string]any{"value": "valid-token"}, "", "203.0.113.20")
	require.NoError(t, err)
	resp.Body.Close()
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)

	// Invalid token uses the draft Cap settings and fails.
	resp, err = securityRequest(router, http.MethodPost, verifyPath, map[string]any{"value": "bad-token"}, adminToken, "203.0.113.20")
	require.NoError(t, err)
	resp.Body.Close()
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)

	// Valid token succeeds through the draft Cap server.
	resp, err = securityRequest(router, http.MethodPost, verifyPath, map[string]any{"value": "valid-token"}, adminToken, "203.0.113.20")
	require.NoError(t, err)
	resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, 2, verifyCalls)

	// Testing never writes the draft configuration into the running config.
	assert.Empty(t, app.Conf().Captcha.CapJS.APIEndpoint)
	assert.Empty(t, app.Conf().Captcha.CapJS.KeyID)

	// Unknown preview IDs are rejected.
	resp, err = securityRequest(router, http.MethodGet, "/api/v2/captcha/test/does-not-exist", nil, "", "203.0.113.20")
	require.NoError(t, err)
	resp.Body.Close()
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	resp, err = securityRequest(router, http.MethodPost, "/api/v2/captcha/test/does-not-exist/verify", map[string]any{"value": "x"}, adminToken, "203.0.113.20")
	require.NoError(t, err)
	resp.Body.Close()
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestCaptchaTestRejectsInvalidConfig(t *testing.T) {
	app, router := NewApiTestApp()
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	handler.Captcha(app.App, router.Group("/api/v2"))

	adminToken, err := common.LoginGetUserToken(app.Dao().FindUserByID(1000), app.Conf().AppKey, 60)
	require.NoError(t, err)

	cases := []map[string]any{
		{"capjs": map[string]any{}},
		{"capjs": map[string]any{"key_id": "site-id", "secret_key": "secret", "api_endpoint": "ftp://cap.example"}},
		{"capjs": map[string]any{"key_id": "site-id", "secret_key": "secret", "api_endpoint": "https://cap.example", "wasm_url": "javascript:alert(1)"}},
		{"capjs": map[string]any{"key_id": "site-id", "secret_key": "secret", "api_endpoint": "https://cap.example"}, "origin": "https://admin.example/path"},
	}
	for _, payload := range cases {
		resp, err := securityRequest(router, http.MethodPost, "/api/v2/captcha/test", payload, adminToken, "203.0.113.20")
		require.NoError(t, err)
		resp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode, "payload %v", payload)
	}
}
