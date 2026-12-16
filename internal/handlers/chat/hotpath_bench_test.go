package chat

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"9router/proxy/internal/proxy/executor"
	"9router/proxy/internal/tokensaver"
	"9router/proxy/internal/translator"
)

// buildBenchmarkChatPayload constructs a realistic ~120KB multi-turn OpenAI
// chat completion request with 40 history messages and 8 tool declarations.
func buildBenchmarkChatPayload() []byte {
	var b strings.Builder
	b.Grow(130 * 1024)
	b.WriteString(`{"model":"openai/gpt-4o","stream":true,"max_tokens":4096,"messages":[`)
	b.WriteString(`{"role":"system","content":"You are a helpful coding assistant."}`)
	pad := strings.Repeat("func example() { return nil }\n", 80)
	for i := range 40 {
		role := "user"
		if i%2 == 1 {
			role = "assistant"
		}
		fmt.Fprintf(&b, `,{"role":%q,"content":%q}`, role, fmt.Sprintf("Turn %d:\n%s", i, pad))
	}
	b.WriteString(`],"tools":[`)
	for i := range 8 {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"type":"function","function":{"name":"tool_%d","description":"Run tool %d","parameters":{"type":"object","properties":{"path":{"type":"string"},"recursive":{"type":"boolean"}},"required":["path"]}}}`, i, i)
	}
	b.WriteString(`]}`)
	return []byte(b.String())
}

func BenchmarkHotPath_DetectRequiredCapabilities(b *testing.B) {
	body := buildBenchmarkChatPayload()
	b.ReportAllocs()
	b.SetBytes(int64(len(body)))
	b.ResetTimer()
	for range b.N {
		_ = DetectRequiredCapabilities(body)
	}
}

func BenchmarkHotPath_MaybeStripLegacyMedia(b *testing.B) {
	body := buildBenchmarkChatPayload()
	candidates := []string{"openai/gpt-4o"}
	b.ReportAllocs()
	b.SetBytes(int64(len(body)))
	b.ResetTimer()
	for range b.N {
		_ = maybeStripLegacyMediaBytes(body, candidates)
	}
}

func BenchmarkHotPath_RepairToolCallIDs(b *testing.B) {
	body := buildBenchmarkChatPayload()
	b.ReportAllocs()
	b.SetBytes(int64(len(body)))
	b.ResetTimer()
	for range b.N {
		_ = repairToolCallIDsInJSON(body)
	}
}

func BenchmarkHotPath_SanitizeOpenAITools(b *testing.B) {
	body := buildBenchmarkChatPayload()
	b.ReportAllocs()
	b.SetBytes(int64(len(body)))
	b.ResetTimer()
	for range b.N {
		_, _ = translator.SanitizeOpenAITools(body)
	}
}

func BenchmarkHotPath_SanitizeOutboundToolSchemas(b *testing.B) {
	body := buildBenchmarkChatPayload()
	b.ReportAllocs()
	b.SetBytes(int64(len(body)))
	b.ResetTimer()
	for range b.N {
		_ = sanitizeOutboundToolSchemas(body, "openai")
	}
}

func BenchmarkHotPath_DedupeToolsDeepSeek(b *testing.B) {
	body := buildBenchmarkChatPayload()
	b.ReportAllocs()
	b.SetBytes(int64(len(body)))
	b.ResetTimer()
	for range b.N {
		_ = translator.DedupeToolsDeepSeek(body, "deepseek-chat")
	}
}

func BenchmarkHotPath_InjectReasoningContent(b *testing.B) {
	body := buildBenchmarkChatPayload()
	b.ReportAllocs()
	b.SetBytes(int64(len(body)))
	b.ResetTimer()
	for range b.N {
		_ = executor.InjectReasoningContent(body, "openai")
	}
}

func BenchmarkHotPath_ApplyCodexFastMode(b *testing.B) {
	body := buildBenchmarkChatPayload()
	ctx := context.Background()
	b.ReportAllocs()
	b.SetBytes(int64(len(body)))
	b.ResetTimer()
	for range b.N {
		_, _ = ApplyCodexFastMode(ctx, body, "openai", nil)
	}
}

func BenchmarkHotPath_DetectInjection(b *testing.B) {
	body := buildBenchmarkChatPayload()
	b.ReportAllocs()
	b.SetBytes(int64(len(body)))
	b.ResetTimer()
	for range b.N {
		_ = tokensaver.DetectInjection(body)
	}
}
