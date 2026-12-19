package base

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/goagentd/option"
	"io"
	"testing"
)

func New(
	t *testing.T,
	stream func(
		context.Context,
		string,
		io.Writer,
		...string,
	) face.Stream,
) *Server {
	t.Helper()
	o := option.New()
	o.Workspace = t.TempDir()
	o.Stream = stream

	return &Server{option: o, served: model_context_server.New(t, &o.Web), t: t}
}
