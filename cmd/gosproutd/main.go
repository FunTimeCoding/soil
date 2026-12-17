package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd"
	gosproutdConstant "github.com/funtimecoding/soil/pkg/tool/gosproutd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/option"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gosproutdConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gosproutdConstant.Identity)
			a.Web()
			a.Lite()
			a.Parse()
			o := option.New()
			o.Read(a)
			o.LitePath = a.GetString(argumentConstant.Lite)
			o.SeedDirectory = system.ResolvePath(
				system.WorkDirectory(),
				environment.Required(gosproutdConstant.SeedDirectoryEnvironment),
			)
			gosproutd.Run(x, o, s)
		},
	)
}
