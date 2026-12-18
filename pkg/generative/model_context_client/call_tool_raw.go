package model_context_client

import "github.com/modelcontextprotocol/go-sdk/mcp"

func (c *Client) CallToolRaw(
	name string,
	arguments map[string]any,
) (*mcp.CallToolResult, error) {
	if arguments == nil {
		arguments = map[string]any{}
	}

	return c.session.CallTool(
		c.t.Context(),
		&mcp.CallToolParams{Name: name, Arguments: arguments},
	)
}
