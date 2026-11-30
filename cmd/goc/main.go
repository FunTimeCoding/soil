package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	cephGoc "github.com/funtimecoding/soil/pkg/ceph/goc"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/goc"
	gocConstant "github.com/funtimecoding/soil/pkg/tool/goc/constant"
	"github.com/funtimecoding/soil/pkg/tool/goc/option"
)

func main() {
	s := instrument.NewCommandLine(gocConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gocConstant.Identity)
	a.Instrument(s)
	a.Parse()
	o := option.New()
	o.Command = a.Argument(0)
	o.Directory = cephGoc.ConfigurationDirectory(system.Home())
	goc.Run(o)
}
