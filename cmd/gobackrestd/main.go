package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/tool/gobackrestd"
	gobackrestdConstant "github.com/funtimecoding/soil/pkg/tool/gobackrestd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobackrestd/option"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gobackrestdConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gobackrestdConstant.Identity)
			a.Metric()
			a.Boolean(argumentConstant.Verbose, false, "Verbose output")
			a.Parse()
			o := option.New()
			o.Metric.Address = a.MetricAddress()
			o.Verbose = a.GetBoolean(argumentConstant.Verbose)
			gobackrestd.Run(x, o, s)
		},
	)
}
