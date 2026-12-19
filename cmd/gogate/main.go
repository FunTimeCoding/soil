package main

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gogate"
	gogateConstant "github.com/funtimecoding/soil/pkg/tool/gogate/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogate/sign_in"
	"github.com/funtimecoding/soil/pkg/web/authorization/keychain_store"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/refresh_token"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gogateConstant.Identity)
			defer func() { s.Flush(recover()) }()
			t := terminal.New(s)
			directory, e := refresh_token.Directory()
			errors.PanicOnError(e)
			n := sign_in.New(
				t.Required(webConstant.AuthorizationIssuerEnvironment),
				webConstant.SignInClient,
				directory,
				keychain_store.New(
					webConstant.SignInClient,
					webConstant.SignInClient,
				),
				func(locator string) {
					t.Noticeln(
						fmt.Sprintf(gogateConstant.OpeningFormat, locator),
					)
					system.OpenBrowser(x, locator)
				},
			)
			defer n.Close()
			o := gogate.New(n, t)
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, gogateConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
