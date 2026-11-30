package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gobundle"
	gobundleConstant "github.com/funtimecoding/soil/pkg/tool/gobundle/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobundle/option"
)

func main() {
	s := instrument.NewCommandLine(gobundleConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gobundleConstant.Identity)
	a.Instrument(s)
	a.Parse()
	o := option.New()
	o.Name = a.RequiredPositional(0, "NAME")
	o.Path = a.RequiredPositional(1, "PATH")
	o.Executable = a.RequiredPositional(2, "EXECUTABLE")
	o.Icon = a.RequiredPositional(3, "ICON")
	o.Vendor = a.RequiredPositional(4, "VENDOR")
	o.BundleVersion = a.RequiredPositional(5, "VERSION")
	o.Directory = system.WorkDirectory()
	gobundle.Run(o)
}
