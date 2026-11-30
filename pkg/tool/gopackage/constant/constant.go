package constant

import "github.com/funtimecoding/soil/pkg/identity"

var Identity = identity.New(
	"gopackage",
	"Package builder: GitLab registry archives, Alpine and Debian packages",
	"gopackage <archive|apk|deb>",
)

const (
	ArchiveUsage = "archive"
	AlpineUsage  = "apk <executable> <version>"
	DebianUsage  = "deb <executable> <version>"
)

const (
	MaintainerNameEnvironment = "MAINTAINER_NAME"
	MaintainerMailEnvironment = "MAINTAINER_MAIL"
)
