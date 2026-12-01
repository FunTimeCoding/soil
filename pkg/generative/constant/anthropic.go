package constant

import "regexp"

const (
	AnthropicTokenEnvironment = "ANTHROPIC_TOKEN"
	AnthropicVocabularyLink   = "https://raw.githubusercontent.com/rohangpta/ctoc/main/vocab.json"
	AnthropicVocabularyFile   = "tokenizer.json"

	ClaudeRecentMessageLimit = 50
	ClaudePendingCallLimit   = 64

	ClaudeToolUseBlock    = "tool_use"
	ClaudeToolResultBlock = "tool_result"

	AnthropicBodyElement   = "body"
	AnthropicSiteHost      = "claude.ai"
	AnthropicUsageFragment = "#settings/usage"

	UsageMeterSession   = "Current session"
	UsageMeterWeek      = "This week"
	UsageMeterFableWeek = "Fable this week"
	UsageMeterFable     = "Fable"
	UsageResetMarker    = "Resets "
	UsageScopeFable     = "Fable"

	ClaudeDirectory              = ".claude"
	ClaudeCredentialFile         = ".credentials.json"
	AnthropicCredentialService   = "Claude Code-credentials"
	AnthropicServiceHost         = "api.anthropic.com"
	AnthropicUtilizationPath     = "/api/oauth/usage"
	AnthropicUtilizationBeta     = "oauth-2025-04-20"
	AnthropicBetaHeader          = "anthropic-beta"
	AnthropicBaseLinkEnvironment = "ANTHROPIC_BASE_URL"

	AnthropicLimitWeekly       = "weekly_all"
	AnthropicLimitWeeklyScoped = "weekly_scoped"
)

var (
	ClaudeMarkupTagPattern = regexp.MustCompile(`<[^>]+>`)
	ClaudeAnsiPattern      = regexp.MustCompile(`\x1b\[[0-9;]*m`)
)
