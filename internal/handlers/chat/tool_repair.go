package chat

import (
	"bytes"
	"encoding/json/jsontext"
	"fmt"

	json "9router/proxy/internal/fastjson"
)

var (
	toolRepairNeedle       = []byte(`"tool"`)
	toolRepairEscapeNeedle = []byte(`\u`)
)

// repairToolCallIDsInMap ensures every role: "tool" message has a valid tool_call_id (PR #4090).
// Strict upstreams (NVIDIA, OpenAI, Antigravity) reject requests with HTTP 400 when tool_call_id is missing.
// It reports whether any field was modified.
func repairToolCallIDsInMap(body map[string]any) bool {
	msgs, ok := body["messages"].([]any)
	if !ok || len(msgs) == 0 {
		return false
	}
	return repairToolCallIDsInMessages(msgs)
}

func repairToolCallIDsInMessages(msgs []any) bool {
	var pendingToolCallIDs []string
	toolSeq := 0
	changed := false
	for i, m := range msgs {
		msgMap, ok := m.(map[string]any)
		if !ok {
			continue
		}
		role, _ := msgMap["role"].(string)
		if role == "assistant" {
			if tcs, ok := msgMap["tool_calls"].([]any); ok && len(tcs) > 0 {
				for k, tcRaw := range tcs {
					if tcMap, ok := tcRaw.(map[string]any); ok {
						id, _ := tcMap["id"].(string)
						if id == "" {
							id = fmt.Sprintf("call_%d_%d", toolSeq, k)
							tcMap["id"] = id
							changed = true
						}
						pendingToolCallIDs = append(pendingToolCallIDs, id)
					}
				}
				toolSeq++
			}
		} else if role == "tool" {
			id, _ := msgMap["tool_call_id"].(string)
			if id != "" {
				for idx, p := range pendingToolCallIDs {
					if p == id {
						pendingToolCallIDs = append(pendingToolCallIDs[:idx], pendingToolCallIDs[idx+1:]...)
						break
					}
				}
			} else {
				if len(pendingToolCallIDs) > 0 {
					msgMap["tool_call_id"] = pendingToolCallIDs[0]
					pendingToolCallIDs = pendingToolCallIDs[1:]
				} else {
					msgMap["tool_call_id"] = fmt.Sprintf("call_tool_%d", i)
				}
				changed = true
			}
		}
	}
	return changed
}

// repairToolCallIDsInJSON repairs missing tool_call_id directly on raw JSON body if it contains messages.
// Returns the input slice untouched when no repair is needed.
func repairToolCallIDsInJSON(body []byte) []byte {
	if !bytes.Contains(body, toolRepairNeedle) && !bytes.Contains(body, toolRepairEscapeNeedle) {
		return body
	}
	var m map[string]jsontext.Value
	if err := json.Unmarshal(body, &m); err != nil || m == nil {
		return body
	}
	rawMsgs, ok := m["messages"]
	if !ok {
		return body
	}
	var msgs []any
	if err := json.Unmarshal(rawMsgs, &msgs); err != nil || len(msgs) == 0 {
		return body
	}
	if !repairToolCallIDsInMessages(msgs) {
		return body
	}
	encodedMsgs, err := json.Marshal(msgs)
	if err != nil {
		return body
	}
	m["messages"] = encodedMsgs
	if out, err := json.Marshal(m); err == nil {
		return out
	}
	return body
}
