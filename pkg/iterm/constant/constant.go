package constant

import consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"

const (
	HostEnvironment = "ITERM_HOST"
	DefaultHost     = "127.0.0.1:6124"
	Subject         = "iterm bridge"

	NoTitle = "untitled"
	NoJob   = "unknown"
)

var Format = consoleConstant.ColorFormat.Copy()
