package service

import (
	"bytes"
	"net/http"
	"os"

	"github.com/Wei-Shaw/sub2api/internal/pkg/claude"
	"github.com/tidwall/sjson"
)

// claudeOutboundIdentity* 与 Account.GetOutboundIdentity 的常量一一对应。
const (
	claudeOutboundIdentityHermes = "hermes_agent"
	claudeOutboundIdentityPlain  = "plain"

	// hermesPinnedOpenAISDKVersion 是 Hermes Agent 使用的 OpenAI Python SDK 默认版本号，
	// 可通过 SUB2API_HERMES_OPENAI_SDK_VERSION 覆盖。
	hermesPinnedOpenAISDKVersion = "2.24.0"
	hermesOpenAISDKVersionEnv    = "SUB2API_HERMES_OPENAI_SDK_VERSION"
)

// claudeClientOnlyHeaderNames 是 Claude Code（js 客户端）特有、Python SDK
// 客户端不会发送的请求头。出站身份改写时从请求头集合中整组剥离。
var claudeClientOnlyHeaderNames = []string{
	"X-App",
	"X-Claude-Code-Session-Id",
	"X-Client-Request-Id",
	"Anthropic-Dangerous-Direct-Browser-Access",
}

// genericClientMarkerHeaderNames 是非 Anthropic 协议路径上需要剥离的客户端特征头
// （含 Claude Code / Codex CLI / OpenCode / Stainless 辅助头）。
// 注意不剥离 Chatgpt-Account-Id / Authorization / OpenAI-Beta 等认证与协议必需头。
var genericClientMarkerHeaderNames = []string{
	"X-App",
	"X-Claude-Code-Session-Id",
	"X-Client-Request-Id",
	"Anthropic-Dangerous-Direct-Browser-Access",
	"Originator",
	"Version",
	"X-Codex-Beta-Features",
	"X-Codex-Turn-State",
	"X-Codex-Turn-Metadata",
	"X-Opencode-Session",
	"X-Stainless-Helper-Method",
	"X-Stainless-Raw-Response",
	"X-Stainless-Read-Timeout",
}

var stainlessHeaderNames = []string{
	"X-Stainless-Lang",
	"X-Stainless-Package-Version",
	"X-Stainless-OS",
	"X-Stainless-Arch",
	"X-Stainless-Runtime",
	"X-Stainless-Runtime-Version",
	"X-Stainless-Retry-Count",
	"X-Stainless-Timeout",
	"X-Stainless-Async",
	"X-Stainless-Helper-Method",
	"X-Stainless-Raw-Response",
	"X-Stainless-Read-Timeout",
}

func hermesOpenAISDKVersion() string {
	if v := os.Getenv(hermesOpenAISDKVersionEnv); v != "" {
		return v
	}
	return hermesPinnedOpenAISDKVersion
}

// hermesOpenAIHeaders 返回 Hermes（OpenAI Python SDK）的出站请求头集，
// 不含 anthropic-version / anthropic-beta，适用于 OpenAI 及其他非 Anthropic 协议上游。
func hermesOpenAIHeaders() map[string]string {
	version := hermesOpenAISDKVersion()
	return map[string]string{
		"User-Agent":                  "OpenAI/Python " + version,
		"X-Stainless-Lang":            "python",
		"X-Stainless-Package-Version": version,
		"X-Stainless-OS":              claude.HermesStainlessOS(),
		"X-Stainless-Arch":            claude.HermesStainlessArch(),
		"X-Stainless-Runtime":         "CPython",
		"X-Stainless-Runtime-Version": claude.HermesPythonVersion,
		"X-Stainless-Retry-Count":     "0",
		"X-Stainless-Timeout":         "900",
		"X-Stainless-Async":           "false",
	}
}

// applyAnthropicOutboundIdentityBody 执行出站身份的 body 层改写：
// hermes_agent / plain 均剥掉 metadata（API-key JSON 客户端不带
// metadata.user_id；该字段是 Claude Code 的强身份信号）。
// 调用时机：早于 finalBeta 计算与 body sanitize（剥完的 body 才参与
// beta 对称净化与 CCH 签名）。
func applyAnthropicOutboundIdentityBody(identity string, body []byte) []byte {
	switch identity {
	case claudeOutboundIdentityHermes, claudeOutboundIdentityPlain:
		if bytes.Contains(body, []byte(`"metadata"`)) {
			if next, err := sjson.DeleteBytes(body, "metadata"); err == nil {
				body = next
			}
		}
		return body
	default:
		return body
	}
}

// applyAnthropicOutboundIdentityHeaders 执行出站身份的 header 层改写。
// 注入点契约：在白名单透传与认证头之后、账号级 HeaderOverrides 与
// filterSonnet55ToolsetBetaHeader 之前调用——覆写保留最终决定权。
func applyAnthropicOutboundIdentityHeaders(identity string, h http.Header) {
	switch identity {
	case claudeOutboundIdentityHermes:
		// 剥离 Claude Code 客户端特征头（含白名单透传进来的残留）。
		for _, k := range claudeClientOnlyHeaderNames {
			deleteHeaderAllForms(h, k)
		}
		// 强制覆盖为 Hermes（Anthropic Python SDK）指纹头。
		for k, v := range claude.HermesHeaders() {
			setHeaderRaw(h, k, v)
		}
	case claudeOutboundIdentityPlain:
		// 朴素身份：剥离 CC 特征头与 js 客户端指纹头，不注入替代指纹。
		// User-Agent 显式设置以避免 Go 默认补 Go-http-client/1.1。
		for _, k := range claudeClientOnlyHeaderNames {
			deleteHeaderAllForms(h, k)
		}
		for _, k := range stainlessHeaderNames {
			deleteHeaderAllForms(h, k)
		}
		setHeaderRaw(h, "User-Agent", "sub2api-client/1.0")
		deleteHeaderAllForms(h, "anthropic-beta")
	default:
	}
}

// applyGenericOutboundIdentityHeaders 执行非 Anthropic 协议（OpenAI / Gemini / Grok /
// 各兼容供应商等）的出站身份 header 改写。
// 注入点契约：在默认/客户端透传头之后、账号级 HeaderOverrides 之前调用。
func applyGenericOutboundIdentityHeaders(identity string, h http.Header) {
	if h == nil {
		return
	}
	switch identity {
	case claudeOutboundIdentityHermes:
		for _, k := range genericClientMarkerHeaderNames {
			deleteHeaderAllForms(h, k)
		}
		for k, v := range hermesOpenAIHeaders() {
			setHeaderRaw(h, k, v)
		}
	case claudeOutboundIdentityPlain:
		for _, k := range genericClientMarkerHeaderNames {
			deleteHeaderAllForms(h, k)
		}
		for _, k := range stainlessHeaderNames {
			deleteHeaderAllForms(h, k)
		}
		setHeaderRaw(h, "User-Agent", "sub2api-client/1.0")
	default:
	}
}

// applyAccountGenericOutboundIdentityHeaders 是针对非 Anthropic 协议路径的便捷封装：
// 账号为 nil 或出站身份为 client 时为 no-op。
func applyAccountGenericOutboundIdentityHeaders(account *Account, h http.Header) {
	if account == nil || h == nil {
		return
	}
	if identity := account.GetOutboundIdentity(); identity != OutboundIdentityClient {
		applyGenericOutboundIdentityHeaders(identity, h)
	}
}
