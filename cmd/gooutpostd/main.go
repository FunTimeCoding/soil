package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gooutpostd"
	gooutpostdConstant "github.com/funtimecoding/soil/pkg/tool/gooutpostd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gooutpostd/option"
)

func main() {
	s := instrument.New(gooutpostdConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gooutpostdConstant.Identity)
	a.Web()
	a.Parse()
	o := option.New()
	o.Read(a)
	o.Home = system.Home()
	gooutpostd.Run(o, s)
}
