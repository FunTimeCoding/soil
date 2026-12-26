package option

import "github.com/funtimecoding/soil/pkg/web/option"

type Credential struct {
	option.Web
	Metric        option.Web
	Database      string
	Password      string
	RevealedField []string
}
