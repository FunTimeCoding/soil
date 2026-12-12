package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced"
	golinkacedConstant "github.com/funtimecoding/soil/pkg/tool/golinkaced/constant"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/option"
)

func main() {
	s := instrument.New(golinkacedConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(golinkacedConstant.Identity)
	a.Web()
	a.Metric()
	a.Parse()
	o := option.New()
	o.Metric.Address = a.MetricAddress()
	o.Read(a)
	golinkaced.Run(o, s)
}
