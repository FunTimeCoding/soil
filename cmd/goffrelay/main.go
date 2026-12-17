package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	browserConstant "github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system"
	goffrelayConstant "github.com/funtimecoding/soil/pkg/tool/goffrelay/constant"
	"github.com/funtimecoding/soil/pkg/tool/goffrelay/relay"
	"github.com/funtimecoding/soil/pkg/tool/goffrelay/relay/option"
)

func main() {
	r := reporter.NewOptional(goffrelayConstant.Identity.Name()).Start()
	defer func() { r.RecoverFlush(recover()) }()
	a := argument.NewInstance(goffrelayConstant.Identity)
	a.String(
		argumentConstant.Host,
		browserConstant.FirefoxDefaultHost,
		"Bridge address of gofirefoxd",
	)
	a.String(
		goffrelayConstant.ExtensionFlag,
		goffrelayConstant.Extension,
		"Add-on permitted to spawn the relay",
	)
	a.Parse()
	interrupt.Run(
		func(x context.Context) {
			o := option.New()
			o.Host = a.GetString(argumentConstant.Host)
			o.Extension = a.GetString(goffrelayConstant.ExtensionFlag)

			if e := relay.Run(x, o, a.Argument(1)); e != nil {
				system.Exitf(1, "%s\n", e)
			}
		},
	)
}
