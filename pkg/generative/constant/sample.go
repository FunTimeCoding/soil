package constant

const ModernDiscoverRequest = `{"jsonrpc":"2.0","id":1,"method":"server/discover","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}}}`
const (
	FixtureScratchDirectory  = "tmp"
	FixtureDocumentDirectory = "doc/guide"
	FixtureResource          = "https://charlie.example/mcp"
	FixtureIssuer            = "https://gate.example"
)

var FixtureAllowlist = []string{
	"Bash(app run:*)",
	"Bash(awk:*)",
	"Bash(cat:*)",
	"Bash(cd:*)",
	"Bash(continue)",
	"Bash(echo:*)",
	"Bash(find:*)",
	"Bash(git diff:*)",
	"Bash(grep:*)",
	"Bash(gsed:*)",
	"Bash(head:*)",
	"Bash(kubectl get:*)",
	"Bash(ls:*)",
	"Bash(read:*)",
	"Bash(sed:*)",
	"Bash(set:*)",
	"Bash(wc:*)",
	"Read",
}

const InitializeRequest = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"alfa","version":"1.0.0"}}}`
