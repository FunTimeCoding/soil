package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gopackage"
	gopackageConstant "github.com/funtimecoding/soil/pkg/tool/gopackage/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopackage/option"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gopackageConstant.Identity)
			defer func() { s.Flush(recover()) }()
			d := option.NewDebian()
			d.MaintainerName = environment.Optional(
				gopackageConstant.MaintainerNameEnvironment,
			)
			d.MaintainerMail = environment.Optional(
				gopackageConstant.MaintainerMailEnvironment,
			)
			o := gopackage.New(system.WorkDirectory(), d, terminal.New(s))
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, gopackageConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
