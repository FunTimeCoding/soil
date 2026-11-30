package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gopackage"
	gopackageConstant "github.com/funtimecoding/soil/pkg/tool/gopackage/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopackage/option"
)

func main() {
	s := instrument.NewCommandLine(gopackageConstant.Identity)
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
	argument.CobraExecute(o)
}
