package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/tool/goraidd"
	goraiddConstant "github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/option"
)

func main() {
	s := instrument.New(goraiddConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(goraiddConstant.Identity)
	a.Web()
	a.Database()
	a.Parse()
	o := option.New()
	o.PostgresLocator = a.GetString(argumentConstant.Postgres)
	o.LitePath = a.GetString(argumentConstant.Lite)
	o.LogCachePath = "/srv/arcdps-config"
	o.ElitePath = "/srv/elite-insights"
	o.OutputPath = "/srv/gw2-report"
	o.Read(a)
	goraidd.Run(o, s)
}
