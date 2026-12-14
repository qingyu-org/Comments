package handler_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/artalkjs/artalk/v2/internal/core"
	"github.com/artalkjs/artalk/v2/internal/entity"
	"github.com/artalkjs/artalk/v2/test"
	"github.com/stretchr/testify/require"
)

func TestAIAgentFlowScopesAndReplies(t *testing.T) {
	app, _ := NewApiTestApp()
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	app.Conf().AIAssistant.Enabled = true

	var apiCalls int
	var lastBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/post/hello":
			_, _ = w.Write([]byte(`<nav>菜单</nav><article><p>页面正文</p></article>`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/responses":
			body, _ := io.ReadAll(r.Body)
			lastBody = string(body)
			apiCalls++
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"output_text":"这是AI回复"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	const siteName = "Agent Flow Site"
	app.Dao().FindCreateSite(siteName, server.URL)
	app.Dao().FindCreatePage("/post/hello", "Hello", siteName)
	app.Dao().FindCreatePage("/about", "About", siteName)

	reader, err := app.Dao().NewUser("Reader", "agent-flow-reader@example.org", "")
	require.NoError(t, err)
	agent := entity.AIAgent{
		Name:               "PostHelper",
		Email:              "post-helper@example.org",
		Enabled:            true,
		SiteNames:          siteName,
		PathPatterns:       "/post/*",
		OutOfScopeReply:    "这里不归我管",
		TriggerMode:        entity.AIAgentTriggerMention,
		Prompt:             "你是 {{agent_name}}，根据页面回答。",
		ContentSelector:    "article",
		ContextMode:        entity.AIAgentContextThread,
		MaxContextMessages: 5,
		MaxRounds:          10,
		MaxPageChars:       2000,
		MaxReplyChars:      200,
		APIType:            "responses",
		BaseURL:            server.URL + "/v1",
		AIModel:            "fake-model",
		MaxTokens:          64,
		DailyLimit:         10,
		UserHourlyLimit:    5,
	}
	require.NoError(t, app.Dao().CreateAIAgent(&agent))

	comment := entity.Comment{
		Content:    "@PostHelper 这篇文章讲了什么？",
		PageKey:    "/post/hello",
		SiteName:   siteName,
		UserID:     reader.ID,
		IsVerified: true,
	}
	require.NoError(t, app.Dao().CreateComment(&comment))

	service, err := core.AppService[*core.AIAgentService](app.App)
	require.NoError(t, err)
	service.ReplyToComment(&comment)

	require.Equal(t, 1, apiCalls)
	require.Contains(t, lastBody, "页面正文")
	require.Contains(t, lastBody, "这篇文章讲了什么")
	var reply entity.Comment
	require.NoError(t, app.Dao().DB().Where("rid = ?", comment.ID).First(&reply).Error)
	require.Equal(t, "这是AI回复", reply.Content)
	require.False(t, reply.IsPending)
	require.NotZero(t, reply.UserID)

	outOfScope := entity.Comment{
		Content:    "@PostHelper 你在吗？",
		PageKey:    "/about",
		SiteName:   siteName,
		UserID:     reader.ID,
		IsVerified: true,
	}
	require.NoError(t, app.Dao().CreateComment(&outOfScope))
	service.ReplyToComment(&outOfScope)
	require.Equal(t, 1, apiCalls, "an out-of-scope mention must not call the model")
	var fixed entity.Comment
	require.NoError(t, app.Dao().DB().Where("rid = ?", outOfScope.ID).First(&fixed).Error)
	require.Equal(t, "这里不归我管", fixed.Content)

	// A redelivered event must not post the fixed reply twice.
	service.ReplyToComment(&outOfScope)
	require.Equal(t, 1, apiCalls)
	require.Len(t, repliesTo(t, app, outOfScope.ID), 1)
}

func TestAIAgentAutoScopeFilterRunsBeforePerCommentLimit(t *testing.T) {
	app, _ := NewApiTestApp()
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	app.Conf().AIAssistant.Enabled = true

	var apiCalls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/post/hello":
			_, _ = w.Write([]byte(`<article><p>页面正文</p></article>`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/responses":
			apiCalls++
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"output_text":"这是AI回复"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	const siteName = "Auto Scope Site"
	app.Dao().FindCreateSite(siteName, server.URL)
	app.Dao().FindCreatePage("/post/hello", "Hello", siteName)
	reader, err := app.Dao().NewUser("Auto Reader", "auto-scope-reader@example.org", "")
	require.NoError(t, err)

	// Only the fourth automatic agent applies to the comment page. The first
	// three used to fill the per-comment slots and silence the reply entirely.
	names := []string{"AutoA", "AutoB", "AutoC", "AutoPost"}
	patterns := []string{"/a/*", "/b/*", "/c/*", "/post/*"}
	for i := range names {
		agent := entity.AIAgent{
			Name:               names[i],
			Email:              strings.ToLower(names[i]) + "@example.org",
			Enabled:            true,
			SiteNames:          siteName,
			PathPatterns:       patterns[i],
			OutOfScopeReply:    names[i] + " 不归我管",
			TriggerMode:        entity.AIAgentTriggerAuto,
			Prompt:             "根据页面正文回答。",
			ContentSelector:    "article",
			ContextMode:        entity.AIAgentContextThread,
			MaxContextMessages: 5,
			MaxRounds:          10,
			MaxPageChars:       2000,
			MaxReplyChars:      200,
			APIType:            "responses",
			BaseURL:            server.URL + "/v1",
			AIModel:            "fake-model",
			MaxTokens:          64,
			DailyLimit:         10,
			UserHourlyLimit:    5,
		}
		require.NoError(t, app.Dao().CreateAIAgent(&agent))
	}

	service, err := core.AppService[*core.AIAgentService](app.App)
	require.NoError(t, err)

	comment := entity.Comment{
		Content:    "写得很详细",
		PageKey:    "/post/hello",
		SiteName:   siteName,
		UserID:     reader.ID,
		IsVerified: true,
	}
	require.NoError(t, app.Dao().CreateComment(&comment))
	service.ReplyToComment(&comment)

	require.Equal(t, 1, apiCalls)
	replies := repliesTo(t, app, comment.ID)
	require.Len(t, replies, 1)
	require.Equal(t, "这是AI回复", replies[0].Content)
	require.Equal(t, "AutoPost", app.Dao().FindAIAgentByUserID(replies[0].UserID).Name)

	// An explicit mention wakes its agent outside the path scope and gets the
	// fixed reply; automatic agents stay silent because one comment gets one
	// reply.
	mention := entity.Comment{
		Content:    "@AutoA 你怎么看？",
		PageKey:    "/post/hello",
		SiteName:   siteName,
		UserID:     reader.ID,
		IsVerified: true,
	}
	require.NoError(t, app.Dao().CreateComment(&mention))
	service.ReplyToComment(&mention)

	require.Equal(t, 1, apiCalls)
	replies = repliesTo(t, app, mention.ID)
	require.Len(t, replies, 1)
	require.Equal(t, "AutoA 不归我管", replies[0].Content)
	require.Equal(t, "AutoA", app.Dao().FindAIAgentByUserID(replies[0].UserID).Name)
}

func TestAIAgentPriorityPicksOneReply(t *testing.T) {
	app, _ := NewApiTestApp()
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	app.Conf().AIAssistant.Enabled = true

	var apiCalls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/post/hello":
			_, _ = w.Write([]byte(`<article><p>页面正文</p></article>`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/responses":
			apiCalls++
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"output_text":"这是AI回复"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	const siteName = "Priority Site"
	app.Dao().FindCreateSite(siteName, server.URL)
	app.Dao().FindCreatePage("/post/hello", "Hello", siteName)
	reader, err := app.Dao().NewUser("Priority Reader", "priority-reader@example.org", "")
	require.NoError(t, err)

	createAgent := func(name string, priority int) entity.AIAgent {
		agent := entity.AIAgent{
			Name:               name,
			Email:              strings.ToLower(name) + "@example.org",
			Enabled:            true,
			Priority:           priority,
			SiteNames:          siteName,
			PathPatterns:       "/post/*",
			TriggerMode:        entity.AIAgentTriggerAuto,
			Prompt:             "根据页面正文回答。",
			ContentSelector:    "article",
			ContextMode:        entity.AIAgentContextThread,
			MaxContextMessages: 5,
			MaxRounds:          10,
			MaxPageChars:       2000,
			MaxReplyChars:      200,
			APIType:            "responses",
			BaseURL:            server.URL + "/v1",
			AIModel:            "fake-model",
			MaxTokens:          64,
			DailyLimit:         10,
			UserHourlyLimit:    5,
		}
		require.NoError(t, app.Dao().CreateAIAgent(&agent))
		return agent
	}
	createAgent("AutoLow", 1)
	high := createAgent("AutoHigh", 10)

	service, err := core.AppService[*core.AIAgentService](app.App)
	require.NoError(t, err)

	// Both automatic agents match the page; only the higher priority one answers.
	comment := entity.Comment{
		Content:    "写得很详细",
		PageKey:    "/post/hello",
		SiteName:   siteName,
		UserID:     reader.ID,
		IsVerified: true,
	}
	require.NoError(t, app.Dao().CreateComment(&comment))
	service.ReplyToComment(&comment)

	require.Equal(t, 1, apiCalls)
	replies := repliesTo(t, app, comment.ID)
	require.Len(t, replies, 1)
	require.Equal(t, "AutoHigh", app.Dao().FindAIAgentByUserID(replies[0].UserID).Name)
	require.Equal(t, app.Dao().FindAIAgent(high.ID).UserID, replies[0].UserID)

	// Two explicit mentions also resolve to exactly one agent: the higher
	// priority one, by the stable priority/id ordering.
	mention := entity.Comment{
		Content:    "@AutoLow @AutoHigh 你们怎么看？",
		PageKey:    "/post/hello",
		SiteName:   siteName,
		UserID:     reader.ID,
		IsVerified: true,
	}
	require.NoError(t, app.Dao().CreateComment(&mention))
	service.ReplyToComment(&mention)

	require.Equal(t, 2, apiCalls)
	replies = repliesTo(t, app, mention.ID)
	require.Len(t, replies, 1)
	require.Equal(t, "AutoHigh", app.Dao().FindAIAgentByUserID(replies[0].UserID).Name)
}

func repliesTo(t *testing.T, app *test.TestApp, commentID uint) []entity.Comment {
	t.Helper()
	var replies []entity.Comment
	require.NoError(t, app.Dao().DB().Where("rid = ?", commentID).Order("id").Find(&replies).Error)
	return replies
}

func TestAIAgentReplyOnlyIgnoresMentionsAndAnswersDirectReplies(t *testing.T) {
	app, _ := NewApiTestApp()
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	app.Conf().AIAssistant.Enabled = true

	var apiCalls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/post/hello":
			_, _ = w.Write([]byte(`<article><p>页面正文</p></article>`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/responses":
			apiCalls++
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"output_text":"这是AI回复"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	const siteName = "Reply Only Site"
	app.Dao().FindCreateSite(siteName, server.URL)
	app.Dao().FindCreatePage("/post/hello", "Hello", siteName)
	reader, err := app.Dao().NewUser("Reply Reader", "reply-only-reader@example.org", "")
	require.NoError(t, err)

	agent := entity.AIAgent{
		Name:               "ReplyOnly",
		Email:              "reply-only@example.org",
		Enabled:            true,
		SiteNames:          siteName,
		PathPatterns:       "/post/*",
		TriggerMode:        entity.AIAgentTriggerReply,
		Prompt:             "根据页面正文回答。",
		ContentSelector:    "article",
		ContextMode:        entity.AIAgentContextThread,
		MaxContextMessages: 5,
		MaxRounds:          10,
		MaxPageChars:       2000,
		MaxReplyChars:      200,
		APIType:            "responses",
		BaseURL:            server.URL + "/v1",
		AIModel:            "fake-model",
		MaxTokens:          64,
		DailyLimit:         10,
		UserHourlyLimit:    5,
	}
	require.NoError(t, app.Dao().CreateAIAgent(&agent))

	// A reply-only agent can only be woken by a reply to one of its comments,
	// so give it the identity and comment a first reply would target.
	assistant, err := app.Dao().NewUser(agent.Name, agent.Email, "")
	require.NoError(t, err)
	require.NoError(t, app.Dao().DB().Model(&assistant).Update("is_ai_assistant", true).Error)
	agent.UserID = assistant.ID
	require.NoError(t, app.Dao().UpdateAIAgent(&agent))

	service, err := core.AppService[*core.AIAgentService](app.App)
	require.NoError(t, err)

	mention := entity.Comment{
		Content:    "@ReplyOnly 在吗？",
		PageKey:    "/post/hello",
		SiteName:   siteName,
		UserID:     reader.ID,
		IsVerified: true,
	}
	require.NoError(t, app.Dao().CreateComment(&mention))
	service.ReplyToComment(&mention)

	require.Zero(t, apiCalls, "a reply-only agent must ignore root mentions")
	require.Empty(t, repliesTo(t, app, mention.ID), "a reply-only agent must not reply to a mention")

	agentComment := entity.Comment{
		Content:    "我在这里",
		PageKey:    "/post/hello",
		SiteName:   siteName,
		UserID:     assistant.ID,
		IsVerified: true,
	}
	require.NoError(t, app.Dao().CreateComment(&agentComment))
	reply := entity.Comment{
		Content:    "继续说说",
		PageKey:    "/post/hello",
		SiteName:   siteName,
		UserID:     reader.ID,
		Rid:        agentComment.ID,
		IsVerified: true,
	}
	require.NoError(t, app.Dao().CreateComment(&reply))
	service.ReplyToComment(&reply)

	require.Equal(t, 1, apiCalls)
	replies := repliesTo(t, app, reply.ID)
	require.Len(t, replies, 1)
	require.Equal(t, "这是AI回复", replies[0].Content)
}

func TestAIAgentIgnoresPathEscapesOutsideScope(t *testing.T) {
	app, _ := NewApiTestApp()
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	app.Conf().AIAssistant.Enabled = true

	var apiCalls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`<article><p>页面正文</p></article>`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/responses":
			apiCalls++
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"output_text":"这是AI回复"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	const siteName = "Path Escape Site"
	app.Dao().FindCreateSite(siteName, server.URL)
	app.Dao().FindCreatePage("/post/../about", "About", siteName)
	reader, err := app.Dao().NewUser("Escape Reader", "path-escape-reader@example.org", "")
	require.NoError(t, err)
	agent := entity.AIAgent{
		Name:               "PostAuto",
		Email:              "post-auto@example.org",
		Enabled:            true,
		SiteNames:          siteName,
		PathPatterns:       "/post/*",
		TriggerMode:        entity.AIAgentTriggerAuto,
		Prompt:             "根据页面正文回答。",
		ContentSelector:    "article",
		ContextMode:        entity.AIAgentContextThread,
		MaxContextMessages: 5,
		MaxRounds:          10,
		MaxPageChars:       2000,
		MaxReplyChars:      200,
		APIType:            "responses",
		BaseURL:            server.URL + "/v1",
		AIModel:            "fake-model",
		MaxTokens:          64,
		DailyLimit:         10,
		UserHourlyLimit:    5,
	}
	require.NoError(t, app.Dao().CreateAIAgent(&agent))

	comment := entity.Comment{
		Content:    "这篇写得如何？",
		PageKey:    "/post/../about",
		SiteName:   siteName,
		UserID:     reader.ID,
		IsVerified: true,
	}
	require.NoError(t, app.Dao().CreateComment(&comment))

	service, err := core.AppService[*core.AIAgentService](app.App)
	require.NoError(t, err)
	service.ReplyToComment(&comment)

	require.Zero(t, apiCalls, "a path escaping /post must not wake the agent")
	require.Empty(t, repliesTo(t, app, comment.ID))
}

func TestAIAgentFirstReplyKeepsConcurrentAdminEdits(t *testing.T) {
	app, _ := NewApiTestApp()
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	app.Conf().AIAssistant.Enabled = true

	started := make(chan struct{}, 1)
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/post/hello":
			_, _ = w.Write([]byte(`<article><p>页面正文</p></article>`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/responses":
			started <- struct{}{}
			<-release
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"output_text":"这是AI回复"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	const siteName = "Concurrent Edit Site"
	app.Dao().FindCreateSite(siteName, server.URL)
	app.Dao().FindCreatePage("/post/hello", "Hello", siteName)
	reader, err := app.Dao().NewUser("Edit Reader", "concurrent-edit-reader@example.org", "")
	require.NoError(t, err)
	agent := entity.AIAgent{
		Name:               "EditBot",
		Email:              "edit-bot@example.org",
		Enabled:            true,
		SiteNames:          siteName,
		PathPatterns:       "/post/*",
		TriggerMode:        entity.AIAgentTriggerMention,
		Prompt:             "原始提示词",
		ContentSelector:    "article",
		ContextMode:        entity.AIAgentContextThread,
		MaxContextMessages: 5,
		MaxRounds:          10,
		MaxPageChars:       2000,
		MaxReplyChars:      200,
		APIType:            "responses",
		BaseURL:            server.URL + "/v1",
		AIModel:            "fake-model",
		MaxTokens:          64,
		DailyLimit:         10,
		UserHourlyLimit:    5,
	}
	require.NoError(t, app.Dao().CreateAIAgent(&agent))

	comment := entity.Comment{
		Content:    "@EditBot 这篇文章讲了什么？",
		PageKey:    "/post/hello",
		SiteName:   siteName,
		UserID:     reader.ID,
		IsVerified: true,
	}
	require.NoError(t, app.Dao().CreateComment(&comment))
	service, err := core.AppService[*core.AIAgentService](app.App)
	require.NoError(t, err)

	done := make(chan struct{})
	go func() {
		defer close(done)
		service.ReplyToComment(&comment)
	}()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("model request did not start")
	}

	// The administrator changes the live configuration while the request runs.
	require.NoError(t, app.Dao().DB().Model(&entity.AIAgent{}).Where("id = ?", agent.ID).
		Updates(map[string]any{"enabled": false, "prompt": "管理员修改后的提示词"}).Error)
	close(release)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("agent reply did not finish")
	}

	stored := app.Dao().FindAIAgent(agent.ID)
	require.False(t, stored.Enabled, "a stale snapshot must not re-enable the agent")
	require.Equal(t, "管理员修改后的提示词", stored.Prompt, "a stale snapshot must not revert the prompt")
	require.NotZero(t, stored.UserID, "the first reply must still link the assistant user")
	require.Len(t, repliesTo(t, app, comment.ID), 1)
}
