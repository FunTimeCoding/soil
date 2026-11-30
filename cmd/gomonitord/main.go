package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord"
	gomonitordConstant "github.com/funtimecoding/soil/pkg/tool/gomonitord/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/option"
)

func main() {
	s := instrument.New(gomonitordConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gomonitordConstant.Identity)
	a.Web()
	a.Database()
	a.Parse()
	o := option.New()
	o.Read(a)
	o.PostgresLocator = a.GetString(argumentConstant.Postgres)
	o.LitePath = a.GetString(argumentConstant.Lite)
	gomonitord.Run(o, s)
}
