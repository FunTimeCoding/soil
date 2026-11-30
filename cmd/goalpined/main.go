package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/goalpined"
	goalpinedConstant "github.com/funtimecoding/soil/pkg/tool/goalpined/constant"
	"github.com/funtimecoding/soil/pkg/tool/goalpined/option"
)

func main() {
	i := instrument.New(goalpinedConstant.Identity)
	defer func() { i.Flush(recover()) }()
	a := argument.NewInstance(goalpinedConstant.Identity)
	a.Web()
	a.Parse()
	o := option.New()
	o.Read(a)
	o.SignatureKey = environment.Required(
		goalpinedConstant.SignatureKeyEnvironment,
	)
	goalpined.Run(o, i)
}
