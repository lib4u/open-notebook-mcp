package main

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/mark3labs/mcp-go/mcp"
)

func newRequestID() string {
	return uuid.New().String()
}

// clamp limits v to [lo, hi].
func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

const maxLimit = 100

// --- Response builders --------------------------------------------------

// jsonText marshals a value and returns it as an MCP text content result.
func jsonText(v any) *mcp.CallToolResult {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return errResult(fmt.Sprintf("marshal response: %v", err))
	}
	return mcp.NewToolResultText(string(raw))
}

// errResult returns an MCP error result.
func errResult(msg string) *mcp.CallToolResult {
	return mcp.NewToolResultError(msg)
}

// wrapResult is a convenience to build {request_id, <key>: data}.
func wrapResult(key string, data any) *mcp.CallToolResult {
	return jsonText(map[string]any{
		"request_id": newRequestID(),
		key:          data,
	})
}

// wrapListResult builds {request_id, count, <key>: data}.
func wrapListResult(key string, data any, count int) *mcp.CallToolResult {
	return jsonText(map[string]any{
		"request_id": newRequestID(),
		"count":      count,
		key:          data,
	})
}


