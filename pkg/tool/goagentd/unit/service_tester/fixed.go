package service_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"io"
)

func Fixed(s face.Stream) func(
	context.Context,
	string,
	io.Writer,
	...string,
) face.Stream {
	return func(
		context.Context,
		string,
		io.Writer,
		...string,
	) face.Stream {
		return s
	}
}
