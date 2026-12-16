package constant

import "github.com/funtimecoding/soil/pkg/identity"

var Identity = identity.New(
	"gogate",
	"Sign in to gate once for every command-line tool",
	"gogate <command>",
)

const (
	LoginUsage  = "login"
	StatusUsage = "status"
	LogoutUsage = "logout"

	OpeningFormat      = "Opening gate in your browser - if it does not open: %s"
	SignedInFormat     = "Signed in as %s"
	StatusFormat       = "%s - signed in since %s"
	SignedOut          = "Signed out"
	NotSignedIn        = "Not signed in"
	SessionStartLayout = "2 Jan 15:04"
)
