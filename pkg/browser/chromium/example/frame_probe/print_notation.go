package frame_probe

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/strings"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func printNotation() {
	console.Line("=== raw /json ===")
	r := requester.New(
		locator.New(environment.Required(constant.ChromiumHostEnvironment)).Port(
			strings.MustToInteger(
				environment.Required(constant.ChromiumPortEnvironment),
			),
		).Insecure(),
	).WithPool(stall_client.New().Untrusted().Build())
	defer r.Close()
	b, e := r.Bytes(
		context.Background(),
		request.Get(constant.ChromiumNotationPath),
	)
	errors.PanicOnError(e)
	console.Line(string(b))
}
