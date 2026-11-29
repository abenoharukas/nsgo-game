package main

import (
	"context"
	"encoding/json"
	"testing"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

type fakeAgentMCPClient struct {
	closed bool
}

func (f *fakeAgentMCPClient) ListTools(context.Context, *sdkmcp.ListToolsParams) (*sdkmcp.ListToolsResult, error) {
	return &sdkmcp.ListToolsResult{Tools: []*sdkmcp.Tool{{
		Name:        "scene_edit",
		Description: "Edit a scene",
		InputSchema: map[string]any{"type": "object"},
	}}}, nil
}

func (f *fakeAgentMCPClient) CallTool(_ context.Context, params *sdkmcp.CallToolParams) (*sdkmcp.CallToolResult, error) {
	if params.Name != "scene_edit" {
		return &sdkmcp.CallToolResult{IsError: true, Content: []sdkmcp.Content{&sdkmcp.TextContent{Text: "unknown tool"}}}, nil
	}
	return &sdkmcp.CallToolResult{Content: []sdkmcp.Content{&sdkmcp.TextContent{Text: "edited"}}}, nil
}

func (f *fakeAgentMCPClient) Close() error {
	f.closed = true
	return nil
}

func TestExecuteAgentToolUsesMCPClient(t *testing.T) {
	client := &fakeAgentMCPClient{}
	env := agentEnv{
		mcpState: &agentMCPState{connect: func(context.Context, agentEnv) (agentMCPClient, error) {
			return client, nil
		}},
	}

	list, listErr := executeAgentTool(context.Background(), env, agentToolCall{Name: "mcp_list_tools", Arguments: json.RawMessage(`{}`)})
	if listErr || list != "scene_edit: Edit a scene\n  input_schema: {\"type\":\"object\"}" {
		t.Fatalf("mcp_list_tools = (%q, %v)", list, listErr)
	}

	call, callErr := executeAgentTool(context.Background(), env, agentToolCall{
		Name:      "mcp_call",
		Arguments: json.RawMessage(`{"name":"scene_edit","arguments":{"edits":[]}}`),
	})
	if callErr || call != "edited" {
		t.Fatalf("mcp_call = (%q, %v)", call, callErr)
	}
	if err := env.mcpState.close(); err != nil || !client.closed {
		t.Fatalf("close MCP client: err=%v closed=%v", err, client.closed)
	}
}

func TestExecuteAgentToolRejectsMissingMCPName(t *testing.T) {
	env := agentEnv{mcpState: &agentMCPState{client: &fakeAgentMCPClient{}}}
	out, failed := executeAgentTool(context.Background(), env, agentToolCall{
		Name:      "mcp_call",
		Arguments: json.RawMessage(`{"arguments":{}}`),
	})
	if !failed || out != "error: mcp_call name is required" {
		t.Fatalf("mcp_call missing name = (%q, %v)", out, failed)
	}
}
