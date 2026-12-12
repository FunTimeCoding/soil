package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	directoryConstant "github.com/funtimecoding/soil/pkg/directory/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd"
	godirectorydConstant "github.com/funtimecoding/soil/pkg/tool/godirectoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/option"
)

func main() {
	i := instrument.New(godirectorydConstant.Identity)
	defer func() { i.Flush(recover()) }()
	a := argument.NewInstance(godirectorydConstant.Identity)
	a.Web()
	a.Metric()
	a.Parse()
	o := option.New()
	o.Metric.Address = a.MetricAddress()
	o.Read(a)
	o.Host = environment.Required(directoryConstant.HostEnvironment)
	godirectoryd.Run(o, i)
}
