package handler_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/artalkjs/artalk/v2/internal/core"
	"github.com/artalkjs/artalk/v2/server/common"
	"github.com/artalkjs/artalk/v2/server/handler"
	"github.com/stretchr/testify/require"
)

func TestAIAgentCRUDAndPreview(t *testing.T) {
	app, router := NewApiTestApp()
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	handler.AIAgentList(app.App, router)
	handler.AIAgentCreate(app.App, router)
	handler.AIAgentUpdate(app.App, router)
	handler.AIAgentDelete(app.App, router)
	handler.AIAgentTest(app.App, router)
	handler.AIAgentLogList(app.App, router)

	admin, err := common.LoginGetUserToken(app.Dao().FindUserByID(1000), app.Conf().AppKey, 60)
	require.NoError(t, err)

	create := handler.ParamsAIAgentSave{
		Name:               "Post helper",
		Email:              "post-agent@example.org",
		Enabled:            ptrBool(true),
		SiteNames:          []string{"Site A"},
		PathPatterns:       []string{"/post/*"},
		OutOfScopeReply:    "这里不归我管",
		TriggerMode:        "mention",
		Prompt:             "只回答文章相关问题",
		ContentSelector:    "article",
		ExcludeSelectors:   []string{"nav"},
		ContextMode:        "both",
		MaxContextMessages: 8,
		MaxRounds:          5,
		MaxPageChars:       8000,
		MaxReplyChars:      200,
		MaxTokens:          256,
		DailyLimit:         20,
		UserHourlyLimit:    3,
	}
	var created handler.ResponseAIAgent
	require.NoError(t, json.Unmarshal(flowRequest(t, router, http.MethodPost, "/ai-agents", create, admin, http.StatusOK), &created))
	require.NotZero(t, created.ID)
	require.Equal(t, create.Name, created.Name)
	require.Equal(t, []string{"/post/*"}, created.PathPatterns)
	require.Equal(t, "both", created.ContextMode)
	require.Equal(t, 8, created.MaxContextMessages)

	var list handler.ResponseAIAgentList
	require.NoError(t, json.Unmarshal(flowRequest(t, router, http.MethodGet, "/ai-agents", nil, admin, http.StatusOK), &list))
	require.GreaterOrEqual(t, list.Total, int64(1))
	found := false
	for _, agent := range list.Agents {
		if agent.ID == created.ID {
			found = true
		}
	}
	require.True(t, found)

	var pageHits atomic.Int64
	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pageHits.Add(1)
		_, _ = w.Write([]byte(`<nav>菜单</nav><article><p>文章正文</p></article>`))
	}))
	defer page.Close()
	var preview core.AIAgentPreview
	require.NoError(t, json.Unmarshal(flowRequest(t, router, http.MethodPost, fmt.Sprintf("/ai-agents/%d/test", created.ID),
		handler.ParamsAIAgentTest{URL: page.URL + "/post/hello", SiteName: "Site A"}, admin, http.StatusOK), &preview))
	require.True(t, preview.InScope)
	require.Equal(t, "/post/hello", preview.Path)
	require.Equal(t, "article", preview.Selector)
	require.Contains(t, preview.Text, "文章正文")
	require.NotContains(t, preview.Text, "菜单")
	require.Equal(t, int64(1), pageHits.Load())

	var outside core.AIAgentPreview
	require.NoError(t, json.Unmarshal(flowRequest(t, router, http.MethodPost, fmt.Sprintf("/ai-agents/%d/test", created.ID),
		handler.ParamsAIAgentTest{URL: page.URL + "/about", SiteName: "Site A"}, admin, http.StatusOK), &outside))
	require.False(t, outside.InScope)
	require.Empty(t, outside.Text)
	require.Empty(t, outside.Selector)
	require.Equal(t, int64(1), pageHits.Load(), "an out-of-scope preview must not fetch the page")

	update := create
	update.Enabled = ptrBool(false)
	update.PathPatterns = []string{"/post/*", "/docs/*"}
	var updated handler.ResponseAIAgent
	require.NoError(t, json.Unmarshal(flowRequest(t, router, http.MethodPut, fmt.Sprintf("/ai-agents/%d", created.ID), update, admin, http.StatusOK), &updated))
	require.False(t, updated.Enabled)
	require.Equal(t, []string{"/post/*", "/docs/*"}, updated.PathPatterns)

	flowRequest(t, router, http.MethodDelete, fmt.Sprintf("/ai-agents/%d", created.ID), nil, admin, http.StatusOK)
	require.True(t, app.Dao().FindAIAgent(created.ID).IsEmpty())
}

func TestAIAgentRejectsDuplicateEmail(t *testing.T) {
	app, router := NewApiTestApp()
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	handler.AIAgentCreate(app.App, router)
	admin, err := common.LoginGetUserToken(app.Dao().FindUserByID(1000), app.Conf().AppKey, 60)
	require.NoError(t, err)

	body := handler.ParamsAIAgentSave{Name: "One", Email: "same@example.org", Enabled: ptrBool(true)}
	flowRequest(t, router, http.MethodPost, "/ai-agents", body, admin, http.StatusOK)
	flowRequest(t, router, http.MethodPost, "/ai-agents", handler.ParamsAIAgentSave{Name: "Two", Email: "same@example.org", Enabled: ptrBool(true)}, admin, http.StatusBadRequest)
}

func TestAIAgentCreateKeepsRegexQuantifier(t *testing.T) {
	app, router := NewApiTestApp()
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	handler.AIAgentCreate(app.App, router)
	admin, err := common.LoginGetUserToken(app.Dao().FindUserByID(1000), app.Conf().AppKey, 60)
	require.NoError(t, err)

	const rule = "regex:^/post/[0-9]{1,3}$"
	body := handler.ParamsAIAgentSave{
		Name:         "Regex",
		Email:        "regex-agent@example.org",
		PathPatterns: []string{rule},
	}
	var created handler.ResponseAIAgent
	require.NoError(t, json.Unmarshal(flowRequest(t, router, http.MethodPost, "/ai-agents", body, admin, http.StatusOK), &created))
	require.Equal(t, []string{rule}, created.PathPatterns)
	require.Equal(t, rule, app.Dao().FindAIAgent(created.ID).PathPatterns)
}

func TestAIAgentCreatePreservesExplicitZeroValues(t *testing.T) {
	app, router := NewApiTestApp()
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	handler.AIAgentCreate(app.App, router)
	admin, err := common.LoginGetUserToken(app.Dao().FindUserByID(1000), app.Conf().AppKey, 60)
	require.NoError(t, err)

	body := handler.ParamsAIAgentSave{
		Name:        "Paused",
		Email:       "paused@example.org",
		Enabled:     ptrBool(false),
		TriggerMode: "auto",
		MaxRounds:   0,
	}
	var created handler.ResponseAIAgent
	require.NoError(t, json.Unmarshal(flowRequest(t, router, http.MethodPost, "/ai-agents", body, admin, http.StatusOK), &created))
	require.False(t, created.Enabled)
	require.Zero(t, created.MaxRounds)

	stored := app.Dao().FindAIAgent(created.ID)
	require.False(t, stored.Enabled)
	require.Zero(t, stored.MaxRounds)

	// Omitting the flag keeps the documented enabled-by-default behavior.
	body.Name = "Default On"
	body.Email = "default-on@example.org"
	body.Enabled = nil
	var defaults handler.ResponseAIAgent
	require.NoError(t, json.Unmarshal(flowRequest(t, router, http.MethodPost, "/ai-agents", body, admin, http.StatusOK), &defaults))
	require.True(t, defaults.Enabled)
}

func ptrBool(value bool) *bool {
	return &value
}
