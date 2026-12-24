package constant

import "github.com/funtimecoding/soil/pkg/identity"

var Identity = identity.New(
	"gomcp",
	"List and call the tools of an MCP server named in .mcp.json, or at a URL",
	"gomcp <list|call> <server> ...",
)

const (
	ListCommand = "list"
	CallCommand = "call"

	TokenFlag     = "token"
	DirectoryFlag = "directory"
	RawFlag       = "raw"

	SchemeSeparator = "://"
	ToolLine        = "%s: %s"
)
