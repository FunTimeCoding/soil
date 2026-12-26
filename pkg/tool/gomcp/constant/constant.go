package constant

import "github.com/funtimecoding/soil/pkg/identity"

var Identity = identity.New(
	"gomcp",
	"List and call the tools of an MCP server named in .mcp.json, or at a URL, and check whether servers accept their credential",
	"gomcp <list|call|authenticate> <server> ...",
)

const (
	ListCommand         = "list"
	CallCommand         = "call"
	AuthenticateCommand = "authenticate"

	TokenFlag     = "token"
	DirectoryFlag = "directory"
	RawFlag       = "raw"

	SchemeSeparator = "://"
	ToolLine        = "%s: %s"

	AuthenticatedLine = "%s: authenticated"
	RejectedLine      = "%s: rejected (%d %s)"
	UnreachableLine   = "%s: unreachable (%s)"
	FailedLine        = "%s: failed: %v"
)
