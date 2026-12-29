package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed"
	goraidparsedConstant "github.com/funtimecoding/soil/pkg/tool/goraidparsed/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/option"
	"os"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, goraidparsedConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(goraidparsedConstant.Identity)
			a.Web()
			a.OptionalMetric()
			a.Parse()
			o := option.New()
			o.ParserPath = "/opt/parser"
			o.TemplatePath = "/opt/template/TW5_Top_Stat_Parse.html"
			o.OutputPath = "/srv/gw2-report"
			_, e := os.Stat(o.TemplatePath)
			errors.Panic(e)
			o.Read(a)
			o.Metric.Address = a.MetricAddress()
			goraidparsed.Run(x, o, s)
		},
	)
}
