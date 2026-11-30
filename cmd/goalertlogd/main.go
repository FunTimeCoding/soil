package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd"
	goalertlogdConstant "github.com/funtimecoding/soil/pkg/tool/goalertlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/option"
)

func main() {
	s := instrument.New(goalertlogdConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(goalertlogdConstant.Identity)
	a.Web()
	a.Metric()
	a.Database()
	a.Parse()
	o := option.New()
	o.Read(a)
	o.Metric.Address = a.MetricAddress()
	o.PostgresLocator = a.GetString(argumentConstant.Postgres)
	o.LitePath = a.GetString(argumentConstant.Lite)
	goalertlogd.Run(o, s)
}
