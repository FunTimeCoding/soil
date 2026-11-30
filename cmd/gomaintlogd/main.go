package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd"
	gomaintlogdConstant "github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/option"
)

func main() {
	s := instrument.New(gomaintlogdConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gomaintlogdConstant.Identity)
	a.Web()
	a.Database()
	a.Parse()
	o := option.New()
	o.Read(a)
	o.PostgresLocator = a.GetString(argumentConstant.Postgres)
	o.LitePath = a.GetString(argumentConstant.Lite)
	gomaintlogd.Run(o, s)
}
