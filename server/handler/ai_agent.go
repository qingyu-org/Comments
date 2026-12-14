package handler

import (
	"fmt"
	"strings"
	"time"

	"github.com/artalkjs/artalk/v2/internal/core"
	"github.com/artalkjs/artalk/v2/internal/dao"
	"github.com/artalkjs/artalk/v2/internal/entity"
	"github.com/artalkjs/artalk/v2/internal/utils"
	"github.com/artalkjs/artalk/v2/server/common"
	"github.com/gofiber/fiber/v2"
)

// AIAgentDTO is the admin view of an agent. Lists are expanded for the console
// and the API key itself is never returned.
type AIAgentDTO struct {
	ID                 uint      `json:"id"`
	Name               string    `json:"name"`
	Email              string    `json:"email"`
	Link               string    `json:"link"`
	Enabled            bool      `json:"enabled"`
	Priority           int       `json:"priority"`
	SiteNames          []string  `json:"site_names"`
	PathPatterns       []string  `json:"path_patterns"`
	OutOfScopeReply    string    `json:"out_of_scope_reply"`
	TriggerMode        string    `json:"trigger_mode"`
	WakeWords          []string  `json:"wake_words"`
	Prompt             string    `json:"prompt"`
	ContentSelector    string    `json:"content_selector"`
	ExcludeSelectors   []string  `json:"exclude_selectors"`
	ContextMode        string    `json:"context_mode"`
	MaxContextMessages int       `json:"max_context_messages"`
	MaxRounds          int       `json:"max_rounds"`
	MaxPageChars       int       `json:"max_page_chars"`
	MaxReplyChars      int       `json:"max_reply_chars"`
	Draft              bool      `json:"draft"`
	APIType            string    `json:"api_type"`
	BaseURL            string    `json:"base_url"`
	APIKeySet          bool      `json:"api_key_set"`
	Model              string    `json:"model"`
	MaxTokens          int       `json:"max_tokens"`
	DisableThinking    *bool     `json:"disable_thinking"`
	DailyLimit         int       `json:"daily_limit"`
	UserHourlyLimit    int       `json:"user_hourly_limit"`
	RateLimitMessage   string    `json:"rate_limit_message"`
	UserID             uint      `json:"user_id"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type ParamsAIAgentSave struct {
	Name               string   `json:"name" validate:"required"`
	Email              string   `json:"email" validate:"required"`
	Link               string   `json:"link" validate:"optional"`
	Enabled            *bool    `json:"enabled" validate:"optional"`
	Priority           int      `json:"priority" validate:"optional"`
	SiteNames          []string `json:"site_names" validate:"optional"`
	PathPatterns       []string `json:"path_patterns" validate:"optional"`
	OutOfScopeReply    string   `json:"out_of_scope_reply" validate:"optional"`
	TriggerMode        string   `json:"trigger_mode" validate:"optional"`
	WakeWords          []string `json:"wake_words" validate:"optional"`
	Prompt             string   `json:"prompt" validate:"optional"`
	ContentSelector    string   `json:"content_selector" validate:"optional"`
	ExcludeSelectors   []string `json:"exclude_selectors" validate:"optional"`
	ContextMode        string   `json:"context_mode" validate:"optional"`
	MaxContextMessages int      `json:"max_context_messages" validate:"optional"`
	MaxRounds          int      `json:"max_rounds" validate:"optional"`
	MaxPageChars       int      `json:"max_page_chars" validate:"optional"`
	MaxReplyChars      int      `json:"max_reply_chars" validate:"optional"`
	Draft              bool     `json:"draft" validate:"optional"`
	APIType            string   `json:"api_type" validate:"optional"`
	BaseURL            string   `json:"base_url" validate:"optional"`
	APIKey             string   `json:"api_key" validate:"optional"`
	ClearAPIKey        bool     `json:"clear_api_key" validate:"optional"`
	Model              string   `json:"model" validate:"optional"`
	MaxTokens          int      `json:"max_tokens" validate:"optional"`
	DisableThinking    *bool    `json:"disable_thinking" validate:"optional"`
	DailyLimit         int      `json:"daily_limit" validate:"optional"`
	UserHourlyLimit    int      `json:"user_hourly_limit" validate:"optional"`
	RateLimitMessage   string   `json:"rate_limit_message" validate:"optional"`
}

type ResponseAIAgentList struct {
	Total   int64        `json:"count"`
	Enabled bool         `json:"enabled"` // master switch in content.assistant.enabled
	Ready   bool         `json:"ready"`   // a shared model connection is configured
	Agents  []AIAgentDTO `json:"agents"`
}

type ResponseAIAgent struct {
	AIAgentDTO
}

type ParamsAIAgentTest struct {
	URL      string `json:"url" validate:"required"`
	SiteName string `json:"site_name" validate:"optional"`
}

// @Id           ListAIAgents
// @Summary      List AI agents
// @Tags         AIAgent
// @Security     ApiKeyAuth
// @Produce      json
// @Success      200  {object}  ResponseAIAgentList
// @Failure      403  {object}  Map{msg=string}
// @Router       /ai-agents  [get]
func AIAgentList(app *core.App, router fiber.Router) {
	router.Get("/ai-agents", common.AdminGuard(app, func(c *fiber.Ctx) error {
		agents := app.Dao().FindAllAIAgents()
		conf := app.Conf().AIAssistant
		result := ResponseAIAgentList{
			Total:   int64(len(agents)),
			Enabled: conf.Enabled,
			Ready:   strings.TrimSpace(conf.Model) != "" && strings.TrimSpace(conf.BaseURL) != "",
			Agents:  make([]AIAgentDTO, 0, len(agents)),
		}
		for _, agent := range agents {
			result.Agents = append(result.Agents, buildAIAgentDTO(agent))
		}
		return common.RespData(c, result)
	}))
}

// @Id           CreateAIAgent
// @Summary      Create an AI agent
// @Tags         AIAgent
// @Security     ApiKeyAuth
// @Accept       json
// @Produce      json
// @Param        agent  body  ParamsAIAgentSave  true  "The agent"
// @Success      200  {object}  ResponseAIAgent
// @Failure      400  {object}  Map{msg=string}
// @Failure      403  {object}  Map{msg=string}
// @Router       /ai-agents  [post]
func AIAgentCreate(app *core.App, router fiber.Router) {
	router.Post("/ai-agents", common.AdminGuard(app, func(c *fiber.Ctx) error {
		var p ParamsAIAgentSave
		if ok, resp := common.ParamsDecode(c, &p); !ok {
			return resp
		}
		agent := entity.AIAgent{}
		if err := applyAIAgentParams(app, &agent, p, true); err != nil {
			return common.RespError(c, fiber.StatusBadRequest, err.Error())
		}
		if err := app.Dao().CreateAIAgent(&agent); err != nil {
			return common.RespError(c, fiber.StatusInternalServerError, "Failed to create agent")
		}
		return common.RespData(c, ResponseAIAgent{AIAgentDTO: buildAIAgentDTO(agent)})
	}))
}

// @Id           UpdateAIAgent
// @Summary      Update an AI agent
// @Tags         AIAgent
// @Security     ApiKeyAuth
// @Accept       json
// @Produce      json
// @Param        id     path  int                true  "Agent ID"
// @Param        agent  body  ParamsAIAgentSave  true  "The agent"
// @Success      200  {object}  ResponseAIAgent
// @Failure      400  {object}  Map{msg=string}
// @Failure      403  {object}  Map{msg=string}
// @Failure      404  {object}  Map{msg=string}
// @Router       /ai-agents/{id}  [put]
func AIAgentUpdate(app *core.App, router fiber.Router) {
	router.Put("/ai-agents/:id", common.AdminGuard(app, func(c *fiber.Ctx) error {
		id, err := c.ParamsInt("id")
		if err != nil || id < 1 {
			return common.RespError(c, fiber.StatusBadRequest, "invalid agent ID")
		}
		agent := app.Dao().FindAIAgent(uint(id))
		if agent.IsEmpty() {
			return common.RespError(c, fiber.StatusNotFound, "Agent not found")
		}
		var p ParamsAIAgentSave
		if ok, resp := common.ParamsDecode(c, &p); !ok {
			return resp
		}
		if err := applyAIAgentParams(app, &agent, p, false); err != nil {
			return common.RespError(c, fiber.StatusBadRequest, err.Error())
		}
		if agent.UserID != 0 {
			if user := app.Dao().FindUserByID(agent.UserID); !user.IsEmpty() {
				user.Name = agent.Name
				user.Email = agent.Email
				user.Link = agent.Link
				user.IsAIAssistant = true
				if err := app.Dao().UpdateUser(&user); err != nil {
					return common.RespError(c, fiber.StatusInternalServerError, "Failed to update agent identity")
				}
			}
		}
		if err := app.Dao().UpdateAIAgent(&agent); err != nil {
			return common.RespError(c, fiber.StatusInternalServerError, "Failed to update agent")
		}
		return common.RespData(c, ResponseAIAgent{AIAgentDTO: buildAIAgentDTO(agent)})
	}))
}

// @Id           DeleteAIAgent
// @Summary      Delete an AI agent
// @Tags         AIAgent
// @Security     ApiKeyAuth
// @Produce      json
// @Param        id  path  int  true  "Agent ID"
// @Success      200  {object}  Map{msg=string}
// @Failure      403  {object}  Map{msg=string}
// @Failure      404  {object}  Map{msg=string}
// @Router       /ai-agents/{id}  [delete]
func AIAgentDelete(app *core.App, router fiber.Router) {
	router.Delete("/ai-agents/:id", common.AdminGuard(app, func(c *fiber.Ctx) error {
		id, err := c.ParamsInt("id")
		if err != nil || id < 1 {
			return common.RespError(c, fiber.StatusBadRequest, "invalid agent ID")
		}
		agent := app.Dao().FindAIAgent(uint(id))
		if agent.IsEmpty() {
			return common.RespError(c, fiber.StatusNotFound, "Agent not found")
		}
		if err := app.Dao().DeleteAIAgent(&agent); err != nil {
			return common.RespError(c, fiber.StatusInternalServerError, "Failed to delete agent")
		}
		return common.RespSuccess(c)
	}))
}

// @Id           TestAIAgent
// @Summary      Preview an agent's scope and content selector
// @Tags         AIAgent
// @Security     ApiKeyAuth
// @Accept       json
// @Produce      json
// @Param        id    path  int                  true  "Agent ID"
// @Param        test  body  ParamsAIAgentTest    true  "The URL to inspect"
// @Success      200  {object}  core.AIAgentPreview
// @Failure      400  {object}  Map{msg=string}
// @Failure      403  {object}  Map{msg=string}
// @Failure      404  {object}  Map{msg=string}
// @Router       /ai-agents/{id}/test  [post]
func AIAgentTest(app *core.App, router fiber.Router) {
	router.Post("/ai-agents/:id/test", common.AdminGuard(app, func(c *fiber.Ctx) error {
		id, err := c.ParamsInt("id")
		if err != nil || id < 1 {
			return common.RespError(c, fiber.StatusBadRequest, "invalid agent ID")
		}
		agent := app.Dao().FindAIAgent(uint(id))
		if agent.IsEmpty() {
			return common.RespError(c, fiber.StatusNotFound, "Agent not found")
		}
		var p ParamsAIAgentTest
		if ok, resp := common.ParamsDecode(c, &p); !ok {
			return resp
		}
		if !utils.ValidateURL(p.URL) || (!strings.HasPrefix(p.URL, "http://") && !strings.HasPrefix(p.URL, "https://")) {
			return common.RespError(c, fiber.StatusBadRequest, "Invalid URL")
		}
		service, err := core.AppService[*core.AIAgentService](app)
		if err != nil {
			return common.RespError(c, fiber.StatusInternalServerError, "AI agent service is unavailable")
		}
		return common.RespData(c, service.Preview(agent, p.URL, p.SiteName))
	}))
}

type ParamsAIAgentLogList struct {
	AgentID  uint   `query:"agent_id" json:"agent_id" validate:"optional"`
	SiteName string `query:"site_name" json:"site_name" validate:"optional"`
	PageKey  string `query:"page_key" json:"page_key" validate:"optional"`
	Status   string `query:"status" json:"status" validate:"optional"`
	Limit    int    `query:"limit" json:"limit" validate:"optional"`
	Offset   int    `query:"offset" json:"offset" validate:"optional"`
}

type AIAgentLogDTO struct {
	ID             uint      `json:"id"`
	AgentID        uint      `json:"agent_id"`
	AgentName      string    `json:"agent_name"`
	CommentID      uint      `json:"comment_id"`
	ReplyCommentID uint      `json:"reply_comment_id"`
	UserID         uint      `json:"user_id"`
	SiteName       string    `json:"site_name"`
	PageKey        string    `json:"page_key"`
	PageURL        string    `json:"page_url"`
	Trigger        string    `json:"trigger"`
	Status         string    `json:"status"`
	Model          string    `json:"model"`
	Response       string    `json:"response"`
	Error          string    `json:"error"`
	CreatedAt      time.Time `json:"created_at"`
}

type ResponseAIAgentLogList struct {
	Total int64           `json:"count"`
	Logs  []AIAgentLogDTO `json:"logs"`
}

// @Id           ListAIAgentLogs
// @Summary      List AI agent logs
// @Tags         AIAgent
// @Security     ApiKeyAuth
// @Produce      json
// @Success      200  {object}  ResponseAIAgentLogList
// @Failure      403  {object}  Map{msg=string}
// @Router       /ai-agents/logs  [get]
func AIAgentLogList(app *core.App, router fiber.Router) {
	router.Get("/ai-agents/logs", common.AdminGuard(app, func(c *fiber.Ctx) error {
		var p ParamsAIAgentLogList
		if ok, resp := common.ParamsDecode(c, &p); !ok {
			return resp
		}
		q := app.Dao().DB().Model(&entity.AIAssistantLog{}).Order("created_at DESC")
		if p.AgentID != 0 {
			q = q.Where("agent_id = ?", p.AgentID)
		}
		if p.SiteName != "" {
			q = q.Where("site_name = ?", p.SiteName)
		}
		if p.PageKey != "" {
			q = q.Where("page_key = ?", p.PageKey)
		}
		if p.Status != "" {
			q = q.Where("status = ?", p.Status)
		}
		var total int64
		if err := q.Count(&total).Error; err != nil {
			return common.RespError(c, fiber.StatusInternalServerError, "AI agent log count failed")
		}
		var logs []entity.AIAssistantLog
		if err := q.Scopes(Paginate(p.Offset, p.Limit)).Find(&logs).Error; err != nil {
			return common.RespError(c, fiber.StatusInternalServerError, "AI agent log query failed")
		}
		result := ResponseAIAgentLogList{Total: total, Logs: make([]AIAgentLogDTO, 0, len(logs))}
		for _, log := range logs {
			result.Logs = append(result.Logs, AIAgentLogDTO{
				ID:             log.ID,
				AgentID:        log.AgentID,
				AgentName:      log.AgentName,
				CommentID:      log.CommentID,
				ReplyCommentID: log.ReplyCommentID,
				UserID:         log.UserID,
				SiteName:       log.SiteName,
				PageKey:        log.PageKey,
				PageURL:        log.PageURL,
				Trigger:        log.Trigger,
				Status:         log.Status,
				Model:          log.AIModel,
				Response:       log.Response,
				Error:          log.Error,
				CreatedAt:      log.CreatedAt,
			})
		}
		return common.RespData(c, result)
	}))
}

// @Id           DeleteAIAgentLog
// @Summary      Delete an AI agent log
// @Tags         AIAgent
// @Security     ApiKeyAuth
// @Produce      json
// @Param        id  path  int  true  "Log ID"
// @Success      200  {object}  Map{msg=string}
// @Failure      403  {object}  Map{msg=string}
// @Failure      404  {object}  Map{msg=string}
// @Router       /ai-agents/logs/{id}  [delete]
func AIAgentLogDelete(app *core.App, router fiber.Router) {
	router.Delete("/ai-agents/logs/:id", common.AdminGuard(app, func(c *fiber.Ctx) error {
		id, err := c.ParamsInt("id")
		if err != nil || id < 1 {
			return common.RespError(c, fiber.StatusBadRequest, "invalid AI agent log ID")
		}
		result := app.Dao().DB().Delete(&entity.AIAssistantLog{}, id)
		if result.Error != nil {
			return common.RespError(c, fiber.StatusInternalServerError, "AI agent log deletion failed")
		}
		if result.RowsAffected == 0 {
			return common.RespError(c, fiber.StatusNotFound, "AI agent log not found")
		}
		return common.RespSuccess(c)
	}))
}

// @Id           ClearAIAgentLogs
// @Summary      Clear AI agent logs
// @Tags         AIAgent
// @Security     ApiKeyAuth
// @Produce      json
// @Success      200  {object}  Map{msg=string}
// @Failure      403  {object}  Map{msg=string}
// @Router       /ai-agents/logs  [delete]
func AIAgentLogClear(app *core.App, router fiber.Router) {
	router.Delete("/ai-agents/logs", common.AdminGuard(app, func(c *fiber.Ctx) error {
		var p struct {
			AgentID  uint   `query:"agent_id" json:"agent_id" validate:"optional"`
			SiteName string `query:"site_name" json:"site_name" validate:"optional"`
		}
		if ok, resp := common.ParamsDecode(c, &p); !ok {
			return resp
		}
		q := app.Dao().DB()
		if p.AgentID != 0 {
			q = q.Where("agent_id = ?", p.AgentID)
		}
		if p.SiteName != "" {
			q = q.Where("site_name = ?", p.SiteName)
		}
		if err := q.Delete(&entity.AIAssistantLog{}).Error; err != nil {
			return common.RespError(c, fiber.StatusInternalServerError, "AI agent log cleanup failed")
		}
		return common.RespSuccess(c)
	}))
}

func buildAIAgentDTO(agent entity.AIAgent) AIAgentDTO {
	return AIAgentDTO{
		ID:                 agent.ID,
		Name:               agent.Name,
		Email:              agent.Email,
		Link:               agent.Link,
		Enabled:            agent.Enabled,
		Priority:           agent.Priority,
		SiteNames:          splitLines(agent.SiteNames),
		PathPatterns:       splitLines(agent.PathPatterns),
		OutOfScopeReply:    agent.OutOfScopeReply,
		TriggerMode:        cmpString(agent.TriggerMode, entity.AIAgentTriggerMention),
		WakeWords:          splitLines(agent.WakeWords),
		Prompt:             agent.Prompt,
		ContentSelector:    agent.ContentSelector,
		ExcludeSelectors:   splitLines(agent.ExcludeSelectors),
		ContextMode:        cmpString(agent.ContextMode, entity.AIAgentContextThread),
		MaxContextMessages: cmpDefault(agent.MaxContextMessages, 10),
		MaxRounds:          agent.MaxRounds,
		MaxPageChars:       cmpDefault(agent.MaxPageChars, 12000),
		MaxReplyChars:      cmpDefault(agent.MaxReplyChars, 300),
		Draft:              agent.Draft,
		APIType:            agent.APIType,
		BaseURL:            agent.BaseURL,
		APIKeySet:          strings.TrimSpace(agent.APIKey) != "",
		Model:              agent.AIModel,
		MaxTokens:          cmpDefault(agent.MaxTokens, 512),
		DisableThinking:    agent.DisableThinking,
		DailyLimit:         cmpDefault(agent.DailyLimit, 40),
		UserHourlyLimit:    cmpDefault(agent.UserHourlyLimit, 5),
		RateLimitMessage:   agent.RateLimitMessage,
		UserID:             agent.UserID,
		CreatedAt:          agent.CreatedAt,
		UpdatedAt:          agent.UpdatedAt,
	}
}

func applyAIAgentParams(app *core.App, agent *entity.AIAgent, p ParamsAIAgentSave, create bool) error {
	name := strings.TrimLeft(strings.TrimSpace(p.Name), "@")
	email := strings.TrimSpace(p.Email)
	if name == "" || email == "" {
		return fmt.Errorf("name and email are required")
	}
	if !utils.ValidateEmail(email) {
		return fmt.Errorf("invalid email")
	}
	if p.Link != "" && !utils.ValidateURL(p.Link) {
		return fmt.Errorf("invalid link")
	}
	triggerMode := cmpString(strings.TrimSpace(p.TriggerMode), entity.AIAgentTriggerMention)
	switch triggerMode {
	case entity.AIAgentTriggerMention, entity.AIAgentTriggerAuto, entity.AIAgentTriggerReply:
	default:
		return fmt.Errorf("unknown trigger_mode %q", triggerMode)
	}
	contextMode := cmpString(strings.TrimSpace(p.ContextMode), entity.AIAgentContextThread)
	switch contextMode {
	case entity.AIAgentContextThread, entity.AIAgentContextPage, entity.AIAgentContextBoth, entity.AIAgentContextNone:
	default:
		return fmt.Errorf("unknown context_mode %q", contextMode)
	}
	apiType := strings.TrimSpace(p.APIType)
	switch apiType {
	case "", "responses", "chat_completions", "anthropic_messages", "deepseek_json_output":
	default:
		return fmt.Errorf("unknown api_type %q", apiType)
	}
	sites := cleanLines(p.SiteNames)
	patterns := cleanLines(p.PathPatterns)
	if len(patterns) > 50 {
		return fmt.Errorf("at most 50 path patterns are allowed")
	}
	if other := app.Dao().FindAIAgentByEmail(email); !other.IsEmpty() && other.ID != agent.ID {
		return fmt.Errorf("email already belongs to agent %q", other.Name)
	}
	if err := checkAgentIdentity(app, name, email); err != nil {
		return err
	}

	agent.Name = name
	agent.Email = email
	agent.Link = strings.TrimSpace(p.Link)
	if p.Enabled != nil {
		agent.Enabled = *p.Enabled
	} else if create {
		// An omitted flag keeps the previous "enabled by default" contract;
		// an explicit false must survive the save.
		agent.Enabled = true
	}
	agent.Priority = p.Priority
	agent.SiteNames = strings.Join(sites, "\n")
	agent.PathPatterns = strings.Join(patterns, "\n")
	agent.OutOfScopeReply = strings.TrimSpace(p.OutOfScopeReply)
	agent.TriggerMode = triggerMode
	agent.WakeWords = strings.Join(cleanLines(p.WakeWords), "\n")
	agent.Prompt = strings.TrimSpace(p.Prompt)
	agent.ContentSelector = strings.TrimSpace(p.ContentSelector)
	agent.ExcludeSelectors = strings.Join(cleanLines(p.ExcludeSelectors), "\n")
	agent.ContextMode = contextMode
	agent.MaxContextMessages = clamp(cmpDefault(p.MaxContextMessages, 10), 0, 50)
	agent.MaxRounds = clamp(p.MaxRounds, 0, 100)
	agent.MaxPageChars = clamp(cmpDefault(p.MaxPageChars, 12000), 0, 50000)
	agent.MaxReplyChars = clamp(cmpDefault(p.MaxReplyChars, 300), 0, 2000)
	agent.Draft = p.Draft
	agent.APIType = apiType
	agent.BaseURL = strings.TrimSpace(p.BaseURL)
	if p.ClearAPIKey {
		agent.APIKey = ""
	} else if strings.TrimSpace(p.APIKey) != "" {
		agent.APIKey = strings.TrimSpace(p.APIKey)
	}
	agent.AIModel = strings.TrimSpace(p.Model)
	agent.MaxTokens = clamp(cmpDefault(p.MaxTokens, 512), 0, 32000)
	agent.DisableThinking = p.DisableThinking
	agent.DailyLimit = clamp(cmpDefault(p.DailyLimit, 40), 0, 100000)
	agent.UserHourlyLimit = clamp(cmpDefault(p.UserHourlyLimit, 5), 0, 100000)
	agent.RateLimitMessage = strings.TrimSpace(p.RateLimitMessage)
	if create && agent.RateLimitMessage == "" {
		agent.RateLimitMessage = "当前小助手累啦，晚点再来看看吧~"
	}
	return nil
}

func checkAgentIdentity(app *core.App, name, email string) error {
	users, err := dao.QueryUsersByEmail(app.Dao().DB(), email)
	if err != nil {
		return err
	}
	for _, user := range users {
		if !strings.EqualFold(strings.TrimSpace(user.Name), name) || user.IsAIAssistant {
			continue
		}
		if user.IsAdmin || user.Password != "" {
			return fmt.Errorf("the agent identity collides with a login account")
		}
		var identities int64
		if err := app.Dao().DB().Model(&entity.AuthIdentity{}).Where("user_id = ?", user.ID).Count(&identities).Error; err != nil {
			return err
		}
		if identities > 0 {
			return fmt.Errorf("the agent identity collides with a linked account")
		}
		var comments int64
		if err := app.Dao().DB().Model(&entity.Comment{}).Where("user_id = ?", user.ID).Count(&comments).Error; err != nil {
			return err
		}
		if comments > 0 {
			return fmt.Errorf("the agent identity collides with an existing commenter")
		}
	}
	return nil
}

func splitLines(value string) []string {
	result := []string{}
	add := func(item string) {
		if item = strings.TrimSpace(item); item != "" {
			result = append(result, item)
		}
	}
	for _, line := range strings.FieldsFunc(value, func(r rune) bool {
		return r == '\n' || r == '\r'
	}) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// A regex rule owns its commas, e.g. a {1,3} quantifier.
		if strings.HasPrefix(line, "regex:") {
			add(line)
			continue
		}
		for _, item := range strings.FieldsFunc(line, func(r rune) bool {
			return r == ',' || r == ';'
		}) {
			add(item)
		}
	}
	return result
}

func cleanLines(values []string) []string {
	seen := make(map[string]bool, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		for _, line := range splitLines(value) {
			if seen[line] {
				continue
			}
			seen[line] = true
			result = append(result, line)
		}
	}
	return result
}

func cmpString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func cmpDefault(value, fallback int) int {
	if value > 0 {
		return value
	}
	return fallback
}

func clamp(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
