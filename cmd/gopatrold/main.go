package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/gopatrold"
	gopatroldConstant "github.com/funtimecoding/soil/pkg/tool/gopatrold/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopatrold/option"
)

func main() {
	s := instrument.New(gopatroldConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gopatroldConstant.Identity)
	a.Metric()
	a.Boolean(argumentConstant.Verbose, false, "Verbose output")
	a.Parse()
	o := option.New()
	o.Metric.Address = a.MetricAddress()
	o.Verbose = a.GetBoolean(argumentConstant.Verbose)
	o.Instances = environment.Slice(gopatroldConstant.InstanceEnvironment)
	gopatrold.Run(o, s)
}
