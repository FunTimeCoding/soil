package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/gochromed"
	gochromedConstant "github.com/funtimecoding/soil/pkg/tool/gochromed/constant"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/option"
)

func main() {
	s := instrument.New(gochromedConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gochromedConstant.Identity)
	a.Web()
	a.Parse()
	o := option.New()
	o.Read(a)
	o.DownloadDirectory = environment.Required(
		gochromedConstant.DownloadDirectoryEnvironment,
	)
	gochromed.Run(o, s)
}
