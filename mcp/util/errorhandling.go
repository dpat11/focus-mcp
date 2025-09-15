package util

import "github.com/modelcontextprotocol/go-sdk/mcp"

func WrapErrorAsCallToolResult(err error) *mcp.CallToolResult {
	textContent := &mcp.TextContent{
		Text: err.Error(),
	}
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{textContent},
	}
}
