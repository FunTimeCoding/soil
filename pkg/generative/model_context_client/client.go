package model_context_client

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"testing"
)

type Client struct {
	t       *testing.T
	session *mcp.ClientSession
}
