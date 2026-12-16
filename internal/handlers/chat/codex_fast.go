package chat

import (
	"context"
	"encoding/json/jsontext"

	json "9router/proxy/internal/fastjson"
	"9router/proxy/internal/thinking"
)

// ApplyCodexFastMode enforces the 5-level precedence hierarchy for Codex Fast Mode,
// model suffix service tier overrides, and model name cleaning, ensuring caller
// byte immutability and provider isolation.
func ApplyCodexFastMode(ctx context.Context, body []byte, provider string, accountFastOpt *bool) ([]byte, bool) {
	if (provider != "codex" && provider != "openai") || len(body) == 0 {
		return body, false
	}

	var payload map[string]jsontext.Value
	if err := json.Unmarshal(body, &payload); err != nil || payload == nil {
		return body, false
	}

	modified := false

	// Model suffix tier override (takes precedence over request body tier) and canonical model cleaning
	if rawModel, ok := payload["model"]; ok {
		var m string
		if err := json.Unmarshal(rawModel, &m); err == nil {
			clean, intent := thinking.ParseSuffix(m)
			if clean != m {
				if encoded, err := json.Marshal(clean); err == nil {
					payload["model"] = encoded
					modified = true
				}
			}
			if intent != nil && intent.Tier != "" {
				if encoded, err := json.Marshal(intent.Tier); err == nil {
					payload["service_tier"] = encoded
					modified = true
				}
			}
		}
	}
	if intent := thinking.SuffixIntentFromContext(ctx); intent != nil && intent.Tier != "" {
		if encoded, err := json.Marshal(intent.Tier); err == nil {
			payload["service_tier"] = encoded
			modified = true
		}
	}

	if modified {
		if _, hasTier := payload["service_tier"]; hasTier {
			if out, err := json.Marshal(payload); err == nil {
				return out, true
			}
		}
	}

	// For codex provider, continue with levels 1-5
	if provider == "codex" {
		// Level 1: Explicit service_tier presence
		if stRaw, hasServiceTier := payload["service_tier"]; hasServiceTier {
			var stStr string
			if err := json.Unmarshal(stRaw, &stStr); err == nil && stStr == "fast" {
				payload["service_tier"] = jsontext.Value(`"priority"`)
				out, err := json.Marshal(payload)
				if err != nil {
					return body, false
				}
				return out, true
			}
			if modified {
				if out, err := json.Marshal(payload); err == nil {
					return out, true
				}
			}
			return body, false
		}

		// Level 2: Speed present, whatever its value, blocks the account default.
		if _, hasSpeed := payload["speed"]; hasSpeed {
			if modified {
				if out, err := json.Marshal(payload); err == nil {
					return out, true
				}
			}
			return body, false
		}

		// Level 3: Intent absent -> check per-account preference (strict boolean true)
		if accountFastOpt != nil && *accountFastOpt {
			payload["service_tier"] = jsontext.Value(`"priority"`)
			out, err := json.Marshal(payload)
			if err != nil {
				return body, false
			}
			return out, true
		}
	}

	if modified {
		if out, err := json.Marshal(payload); err == nil {
			return out, true
		}
	}

	return body, false
}
