package constant

import "github.com/funtimecoding/soil/pkg/identity"

var Identity = identity.New(
	"gosqlite",
	"SQLite store CLI for gosqlited",
	"gosqlite [command]",
)

const (
	HostEnvironment     = "GOSQLITE_HOST"
	PortEnvironment     = "GOSQLITE_PORT"
	InsecureEnvironment = "GOSQLITE_INSECURE"
	TokenEnvironment    = "GOSQLITE_TOKEN"
)
