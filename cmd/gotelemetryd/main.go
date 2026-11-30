package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd"
	gotelemetrydConstant "github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/option"
)

func main() {
	s := instrument.New(gotelemetrydConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gotelemetrydConstant.Identity)
	a.Web()
	a.Database()
	a.Parse()
	o := option.New()
	o.Read(a)
	o.PostgresLocator = a.GetString(argumentConstant.Postgres)
	o.LitePath = a.GetString(argumentConstant.Lite)
	gotelemetryd.Run(o, s)
}
