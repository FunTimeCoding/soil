package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/gochromed"
	gochromedConstant "github.com/funtimecoding/soil/pkg/tool/gochromed/constant"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/option"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gochromedConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gochromedConstant.Identity)
			a.Web()
			a.OptionalMetric()
			a.Parse()
			o := option.New()
			o.Read(a)
			o.Metric.Address = a.MetricAddress()
			o.DownloadDirectory = environment.Required(
				gochromedConstant.DownloadDirectoryEnvironment,
			)
			gochromed.Run(x, o, s)
		},
	)
}
