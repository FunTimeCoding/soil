package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd"
	gosecretdConstant "github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/option"
)

func main() {
	s := instrument.New(gosecretdConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gosecretdConstant.Identity)
	a.Web()
	a.Metric()
	a.Parse()
	o := option.New()
	o.Metric.Address = a.MetricAddress()
	o.Read(a)
	gosecretd.Run(o, s)
}
