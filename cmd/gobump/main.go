package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobump"
	gobumpConstant "github.com/funtimecoding/soil/pkg/tool/gobump/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobump/option"
)

func main() {
	s := instrument.NewCommandLine(gobumpConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gobumpConstant.Identity)
	a.Instrument(s)
	a.Parse()
	o := option.New()
	o.Increase = a.RequiredPositional(0, "INCREASE")
	o.Directory = system.WorkDirectory()

	if e := gobump.Run(o); e != nil {
		terminal.New(s).Exitf("%s\n", e)
	}
}
