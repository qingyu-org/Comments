package core

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/artalkjs/artalk/v2/internal/config"
	"github.com/artalkjs/artalk/v2/internal/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAgentScopeNormalizesDotSegmentsBeforeMatching(t *testing.T) {
	agent := entity.AIAgent{PathPatterns: "/post/*"}
	for _, tc := range []struct {
		name    string
		key     string
		url     string
		matched bool
	}{
		{"plain page key", "/post/hello", "", true},
		{"dot segment escapes scope", "/post/../about", "", false},
		{"current dir segment stays inside", "/post/./hello", "", true},
		{"encoded parent segment escapes scope", "", "https://example.com/post/%2e%2e/about", false},
		{"url path stays inside", "", "https://example.com/post/hello", true},
		{"backslash parent segment escapes scope", `\post\..\about`, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page := entity.Page{Key: tc.key, SiteName: "Blog"}
			assert.Equal(t, tc.matched, matchAgentScope(agent, page, tc.url).Matched)
		})
	}
}

func TestMatchAgentPath(t *testing.T) {
	tests := []struct {
		pattern   string
		candidate string
		matched   bool
	}{
		{"/post/*", "/post/hello", true},
		{"/post/*", "/post/2026/hello", true},
		{"/post/*", "/about", false},
		{"/post/", "/post/hello", true},
		{"/post/hello", "/post/hello", true},
		{"/post/hello", "/post/hello/world", false},
		{"/blog/*/comments", "/blog/a/comments", true},
		{"/blog/*/comments", "/blog/a/b/comments", true},
		{"regex:^/api/v[0-9]+/", "/api/v2/users", true},
		{"regex:^/api/v[0-9]+/", "/api/latest/users", false},
		{"regex:^/post/[0-9]{1,3}$", "/post/12", true},
		{"regex:^/post/[0-9]{1,3}$", "/post/1234", false},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.matched, matchAgentPath(tt.pattern, tt.candidate), "%s ~ %s", tt.pattern, tt.candidate)
	}
}

func TestMatchAgentScope(t *testing.T) {
	agent := entity.AIAgent{SiteNames: "Blog\nDocs", PathPatterns: "/post/*"}
	page := entity.Page{Key: "/post/hello", SiteName: "Blog"}
	assert.True(t, matchAgentScope(agent, page, "https://blog.example.com/post/hello").Matched)

	page.SiteName = "Other"
	assert.False(t, matchAgentScope(agent, page, "https://other.example.com/post/hello").Matched)

	page = entity.Page{Key: "/post/hello", SiteName: "Blog"}
	agent.PathPatterns = ""
	assert.True(t, matchAgentScope(agent, page, "").Matched)

	agent.PathPatterns = "/post/*"
	page.Key = ""
	assert.False(t, matchAgentScope(agent, page, "").Matched)
}

func TestMentionsAgent(t *testing.T) {
	agent := entity.AIAgent{Name: "小助手"}
	assert.True(t, mentionsAgent("请回答 @小助手 这个问题", agent))
	assert.False(t, mentionsAgent("普通评论", agent))

	agent = entity.AIAgent{Name: "bot"}
	assert.True(t, mentionsAgent("@bot help", agent))
	assert.False(t, mentionsAgent("@bot2 help", agent))

	agent = entity.AIAgent{Name: "小助手", WakeWords: "/ask\n@小清"}
	assert.True(t, mentionsAgent("/ask 你好", agent))
	assert.True(t, mentionsAgent("@小清 你好", agent))
	assert.False(t, mentionsAgent("@小助手 你好", agent))
}

func TestSplitAgentList(t *testing.T) {
	assert.Equal(t, []string{"/post/*", "/docs/*", "/news/*"}, splitAgentList("/post/*\n/docs/*, /news/*;\n"))
	assert.Empty(t, splitAgentList(" , \n"))
	// Commas inside a regex quantifier belong to the rule.
	assert.Equal(t, []string{"regex:^/post/[0-9]{1,3}$"}, splitAgentList("regex:^/post/[0-9]{1,3}$"))
	assert.Equal(t, []string{"/a/*", "regex:^/b/[0-9]{2,4}$"}, splitAgentList("/a/*\nregex:^/b/[0-9]{2,4}$"))
}

func TestFetchPageTextForAgentFallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<nav>菜单</nav><article><p>文章正文</p><figure>图片说明</figure></article><div class="post-content">备用正文</div>`))
	}))
	defer server.Close()

	text, selector, err := fetchPageTextForAgent(server.Client(), server.URL, 100, "", []string{"figure"})
	require.NoError(t, err)
	assert.Equal(t, "article", selector)
	assert.Contains(t, text, "文章正文")
	assert.NotContains(t, text, "图片说明")
	assert.NotContains(t, text, "菜单")

	text, selector, err = fetchPageTextForAgent(server.Client(), server.URL, 100, ".post-content", nil)
	require.NoError(t, err)
	assert.Equal(t, ".post-content", selector)
	assert.Contains(t, text, "备用正文")

	_, selector, err = fetchPageTextForAgent(server.Client(), server.URL, 100, ".missing", nil)
	require.NoError(t, err)
	assert.Equal(t, "article", selector, "a broken custom selector falls back to the built-in chain")
}

func TestBuildAgentSystemPrompt(t *testing.T) {
	agent := entity.AIAgent{Name: "小助手", Prompt: "你是 {{agent_name}}，页面是 {{page_title}}。"}
	page := entity.Page{Title: "标题", SiteName: "站点"}
	current := entity.Comment{Content: "当前问题"}
	prompt := buildAgentSystemPrompt(agent, page, "https://example.com/post/1", "正文", "article", nil, &current)
	assert.Contains(t, prompt, "你是 小助手")
	assert.Contains(t, prompt, "页面是 标题")
	assert.NotContains(t, prompt, "{{agent_name}}")

	agent.Prompt = ""
	prompt = buildAgentSystemPrompt(agent, page, "https://example.com/post/1", "正文", "article", nil, &current)
	assert.Contains(t, prompt, "<<<PAGE_CONTENT>>>")
	assert.Contains(t, prompt, "正文")
	assert.Contains(t, prompt, "安全规则")
}

func TestAgentEndpointAndExtractText(t *testing.T) {
	runtime := aiAgentRuntime{
		APIType: config.AIAPITypeResponses,
		BaseURL: "https://example.com/v1",
		Model:   "model",
	}
	endpoint, err := agentEndpoint(runtime)
	require.NoError(t, err)
	assert.Equal(t, "https://example.com/v1/responses", endpoint)

	runtime.APIType = config.AIAPITypeAnthropic
	endpoint, err = agentEndpoint(runtime)
	require.NoError(t, err)
	assert.Equal(t, "https://example.com/v1/messages", endpoint)

	runtime.APIType = config.AIAPITypeChatCompletions
	endpoint, err = agentEndpoint(runtime)
	require.NoError(t, err)
	assert.Equal(t, "https://example.com/v1/chat/completions", endpoint)

	_, err = agentEndpoint(aiAgentRuntime{APIType: config.AIAPIType("unsupported"), BaseURL: "https://example.com/v1", Model: "model"})
	assert.ErrorContains(t, err, "unknown ai agent api_type")

	text, err := extractAssistantText(config.AIAPITypeResponses, []byte(`{"output":[{"content":[{"type":"output_text","text":"响应内容"}]}]}`))
	require.NoError(t, err)
	assert.Equal(t, "响应内容", text)
	text, err = extractAssistantText(config.AIAPITypeChatCompletions, []byte(`{"choices":[{"message":{"content":"聊天回复"}}]}`))
	require.NoError(t, err)
	assert.Equal(t, "聊天回复", text)
	text, err = extractAssistantText(config.AIAPITypeAnthropic, []byte(`{"content":[{"type":"text","text":"Claude 回复"}]}`))
	require.NoError(t, err)
	assert.Equal(t, "Claude 回复", text)
}

func TestCollectAncestorComments(t *testing.T) {
	root := entity.Comment{Rid: 0, Content: "root"}
	root.ID = 1
	parent := entity.Comment{Rid: 1, Content: "parent"}
	parent.ID = 2
	currentParent := entity.Comment{Rid: 2, Content: "current parent"}
	currentParent.ID = 3
	comments := map[uint]entity.Comment{1: root, 2: parent, 3: currentParent}
	trigger := entity.Comment{Rid: 3}
	trigger.ID = 4
	context := collectAncestorComments(&trigger, 20, func(id uint) entity.Comment {
		return comments[id]
	})
	require.Len(t, context, 3)
	assert.Equal(t, []uint{1, 2, 3}, []uint{context[0].ID, context[1].ID, context[2].ID})
	limited := collectAncestorComments(&trigger, 2, func(id uint) entity.Comment {
		return comments[id]
	})
	require.Len(t, limited, 2)
	assert.Equal(t, []uint{2, 3}, []uint{limited[0].ID, limited[1].ID})
}

func TestRenderAgentText(t *testing.T) {
	agent := entity.AIAgent{Name: "小助手"}
	page := entity.Page{Title: "标题", SiteName: "站点"}
	text := renderAgentText("{{agent_name}} 只回复 {{path}}（{{page_title}}）", agent, page, "https://example.com/post/1")
	assert.Equal(t, "小助手 只回复 /post/1（标题）", text)
	assert.True(t, strings.Contains(text, "/post/1"))
}
