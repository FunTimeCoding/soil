package option

import "github.com/funtimecoding/soil/pkg/web/option"

type Outpost struct {
	option.Web
	Metric option.Web
	Home   string
}
