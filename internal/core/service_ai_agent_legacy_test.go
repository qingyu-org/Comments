package core

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/artalkjs/artalk/v2/internal/config"
	"github.com/artalkjs/artalk/v2/internal/dao"
	"github.com/artalkjs/artalk/v2/internal/db"
	"github.com/artalkjs/artalk/v2/internal/entity"
	"github.com/stretchr/testify/require"
)

// newLegacyStorageApp builds an uninitialized app over a fresh database so the
// service seeding path can be exercised exactly like an upgrade boot.
func newLegacyStorageApp(t *testing.T, conf *config.Config) (*App, *dao.Dao) {
	t.Helper()
	database, err := db.NewDB(config.DBConf{Type: "sqlite", File: filepath.Join(t.TempDir(), "atk.db")})
	require.NoError(t, err)
	t.Cleanup(func() {
		if sqlDB, err := database.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	d := dao.NewDao(database)
	app := NewApp(conf)
	app.SetDao(d)
	require.True(t, d.FreshAIAgentsTable(), "a fresh database must report a new agent table")
	return app, d
}

func legacyAssistantConf(serverURL string) *config.Config {
	conf := &config.Config{AppKey: "legacy-assistant-test"}
	conf.AIAssistant = config.AIAssistantConf{
		Enabled: true,
		Name:    "LegacyBot",
		Email:   "legacy-bot@example.org",
		Link:    "https://example.org/bot",
		APIType: config.AIAPITypeResponses,
		BaseURL: serverURL + "/v1",
		Model:   "fake-model",
	}
	return conf
}

func legacyModelServer(t *testing.T, calls *int) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`<article><p>页面正文</p></article>`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/responses":
			*calls++
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"output_text":"这是AI回复"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func TestSeedKeepsDisabledLegacyAgent(t *testing.T) {
	conf := legacyAssistantConf("https://example.org")
	conf.AIAssistant.Enabled = false
	app, d := newLegacyStorageApp(t, conf)
	service := NewAIAgentService(app)
	require.NoError(t, service.Init())

	agents := d.FindAllAIAgents()
	require.Len(t, agents, 1)
	require.False(t, agents[0].Enabled, "the seed must keep an explicitly disabled legacy assistant disabled")
}

func TestSeedBindsFlaggedLegacyAssistantUser(t *testing.T) {
	var calls int
	server := legacyModelServer(t, &calls)
	app, d := newLegacyStorageApp(t, legacyAssistantConf(server.URL))

	site := d.FindCreateSite("Legacy Site", server.URL)
	page := d.FindCreatePage("/post/hello", "Hello", site.Name)
	legacy, err := d.NewUser("LegacyBot", "legacy-bot@example.org", "https://example.org/bot")
	require.NoError(t, err)
	require.NoError(t, d.DB().Model(&legacy).Update("is_ai_assistant", true).Error)
	historical := entity.Comment{Content: "历史 AI 回复", PageKey: page.Key, SiteName: site.Name, UserID: legacy.ID, IsVerified: true}
	require.NoError(t, d.CreateComment(&historical))

	service := NewAIAgentService(app)
	require.NoError(t, service.Init())

	agents := d.FindAllAIAgents()
	require.Len(t, agents, 1)
	require.Equal(t, legacy.ID, agents[0].UserID, "the seeded agent must own the historical assistant account")

	reader, err := d.NewUser("Reader", "legacy-reader@example.org", "")
	require.NoError(t, err)
	reply := entity.Comment{Content: "请继续说说", PageKey: page.Key, SiteName: site.Name, UserID: reader.ID, Rid: historical.ID, IsVerified: true}
	require.NoError(t, d.CreateComment(&reply))
	service.ReplyToComment(&reply)

	require.Equal(t, 1, calls, "a direct reply without a mention must wake the legacy agent")
	var answer entity.Comment
	require.NoError(t, d.DB().Where("rid = ?", reply.ID).First(&answer).Error)
	require.Equal(t, "这是AI回复", answer.Content)
}

func TestSeedBindsPreFlagLegacyAssistantIdentity(t *testing.T) {
	var calls int
	server := legacyModelServer(t, &calls)
	app, d := newLegacyStorageApp(t, legacyAssistantConf(server.URL))

	legacy, err := d.NewUser("LegacyBot", "legacy-bot@example.org", "https://example.org/bot")
	require.NoError(t, err)
	require.False(t, legacy.IsAIAssistant)

	service := NewAIAgentService(app)
	require.NoError(t, service.Init())

	agents := d.FindAllAIAgents()
	require.Len(t, agents, 1)
	require.Equal(t, legacy.ID, agents[0].UserID)
	require.True(t, d.FindUserByID(legacy.ID).IsAIAssistant, "the adopted profile must be marked as an assistant")
}

func TestSeedSkipsCredentialedLegacyIdentity(t *testing.T) {
	var calls int
	server := legacyModelServer(t, &calls)
	app, d := newLegacyStorageApp(t, legacyAssistantConf(server.URL))

	user, err := d.NewUser("LegacyBot", "legacy-bot@example.org", "https://example.org/bot")
	require.NoError(t, err)
	require.NoError(t, d.DB().Model(&user).Update("password", "existing").Error)

	service := NewAIAgentService(app)
	require.NoError(t, service.Init())

	agents := d.FindAllAIAgents()
	require.Len(t, agents, 1)
	require.Zero(t, agents[0].UserID, "a login account must never be adopted as an agent")
	require.False(t, d.FindUserByID(user.ID).IsAIAssistant)
}

func TestDirectReplyResolvesUnlinkedLegacyAssistant(t *testing.T) {
	app, d := newLegacyStorageApp(t, legacyAssistantConf("https://example.org"))
	site := d.FindCreateSite("Legacy Site", "https://example.org")
	page := d.FindCreatePage("/post/hello", "Hello", site.Name)
	legacy, err := d.NewUser("LegacyBot", "legacy-bot@example.org", "https://example.org/bot")
	require.NoError(t, err)
	require.NoError(t, d.DB().Model(&legacy).Update("is_ai_assistant", true).Error)

	agent := entity.AIAgent{
		Name: "LegacyBot", Email: "legacy-bot@example.org", Link: "https://example.org/bot",
		Enabled: true, TriggerMode: entity.AIAgentTriggerMention,
	}
	require.NoError(t, d.CreateAIAgent(&agent))
	require.Zero(t, agent.UserID)

	historical := entity.Comment{Content: "历史 AI 回复", PageKey: page.Key, SiteName: site.Name, UserID: legacy.ID, IsVerified: true}
	require.NoError(t, d.CreateComment(&historical))
	reader, err := d.NewUser("Reader", "dispatch-reader@example.org", "")
	require.NoError(t, err)
	reply := entity.Comment{Content: "请继续", PageKey: page.Key, SiteName: site.Name, UserID: reader.ID, Rid: historical.ID, IsVerified: true}
	require.NoError(t, d.CreateComment(&reply))

	service := NewAIAgentService(app)
	candidates := service.candidatesFor(&reply, page, d.GetPageAccessibleURL(&page))
	require.Len(t, candidates, 1)
	require.Equal(t, agent.ID, candidates[0].Agent.ID)
	require.True(t, candidates[0].Explicit)
	require.Equal(t, legacy.ID, d.FindAIAgent(agent.ID).UserID, "dispatch must persist the recovered link")
}
