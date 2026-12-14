package entity

import "gorm.io/gorm"

// Trigger modes decide when an agent wakes up.
const (
	// AIAgentTriggerMention replies when a comment mentions the agent by its
	// wake word, or when the comment is a direct reply to one of its comments.
	AIAgentTriggerMention = "mention"
	// AIAgentTriggerAuto replies to every new comment in its scope, and also
	// honors mentions and direct replies.
	AIAgentTriggerAuto = "auto"
	// AIAgentTriggerReply only replies to direct replies to its own comments.
	AIAgentTriggerReply = "reply"
)

// Context modes decide which comments are sent to the model.
const (
	AIAgentContextThread = "thread" // ancestor chain of the triggering comment
	AIAgentContextPage   = "page"   // latest comments on the same page
	AIAgentContextBoth   = "both"   // ancestors first, then recent page comments
	AIAgentContextNone   = "none"   // no comment history
)

// Column defaults are intentionally not declared here: GORM replaces zero
// values of fields with a `default:` tag, which made "disabled" and
// "0 = unlimited" impossible to save. The admin save path and the legacy seed
// apply their own defaults, and the DAO persists exactly what it is given.
// AIAgent is a comment-section persona. Each agent has its own identity,
// scope, prompt, content selector and model settings, so several agents can
// serve different sections of one site.
type AIAgent struct {
	gorm.Model

	Name     string `gorm:"size:100;index" json:"name"`  // Display name and default wake word
	Email    string `gorm:"size:255;index" json:"email"` // Used to create the agent's comment user
	Link     string `gorm:"size:255" json:"link"`        // Profile URL
	Enabled  bool   `gorm:"index" json:"enabled"`
	Priority int    `gorm:"default:0" json:"priority"` // Higher priority wins when scopes overlap

	SiteNames       string `gorm:"type:text" json:"-"` // One site per line; empty means every site
	PathPatterns    string `gorm:"type:text" json:"-"` // One glob per line, e.g. /post/*; empty means every path
	OutOfScopeReply string `gorm:"type:text" json:"out_of_scope_reply"`
	TriggerMode     string `gorm:"size:16" json:"trigger_mode"`
	WakeWords       string `gorm:"type:text" json:"-"` // One wake word per line; empty means @Name

	Prompt             string `gorm:"type:text" json:"prompt"`
	ContentSelector    string `gorm:"size:255" json:"content_selector"`
	ExcludeSelectors   string `gorm:"type:text" json:"-"` // One selector per line
	ContextMode        string `gorm:"size:16" json:"context_mode"`
	MaxContextMessages int    `json:"max_context_messages"`
	MaxRounds          int    `json:"max_rounds"` // Replies in one thread; 0 = unlimited
	MaxPageChars       int    `json:"max_page_chars"`
	MaxReplyChars      int    `json:"max_reply_chars"`
	Draft              bool   `json:"draft"` // Save replies as pending comments

	APIType         string `gorm:"size:32" json:"api_type"` // Empty falls back to the global assistant config
	BaseURL         string `gorm:"size:255" json:"base_url"`
	APIKey          string `gorm:"size:255" json:"-"`
	AIModel         string `gorm:"size:255" json:"model"`
	MaxTokens       int    `json:"max_tokens"`
	DisableThinking *bool  `json:"disable_thinking"`

	DailyLimit       int    `json:"daily_limit"`
	UserHourlyLimit  int    `json:"user_hourly_limit"`
	RateLimitMessage string `gorm:"type:text" json:"rate_limit_message"`

	UserID uint `gorm:"index" json:"user_id"` // Assistant identity created on first reply
}

func (a AIAgent) IsEmpty() bool {
	return a.ID == 0
}
