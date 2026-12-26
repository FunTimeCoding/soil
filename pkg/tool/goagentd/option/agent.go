package option

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/web/option"
	"io"
)

type Agent struct {
	option.Web
	Metric    option.Web
	Workspace string
	Stream    func(
		context.Context,
		string,
		io.Writer,
		...string,
	) face.Stream
}
