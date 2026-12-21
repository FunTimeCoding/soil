package constant

import "github.com/funtimecoding/soil/pkg/identity"

var Identity = identity.New(
	"gogate",
	"Log in to gate once for every command-line tool",
	"gogate <command>",
)

const (
	LoginUsage  = "login"
	StatusUsage = "status"
	LogoutUsage = "logout"

	OpeningFormat       = "Opening gate in your browser - if it does not open: %s"
	AuthenticatedFormat = "Authenticated as %s"
	StatusFormat        = "%s - authenticated since %s"
	LoggedOut           = "Logged out"
	NotAuthenticated    = "Not authenticated"
	SessionStartLayout  = "2 Jan 15:04"
)
