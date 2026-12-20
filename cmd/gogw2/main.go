package main

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/gw2"
	"github.com/funtimecoding/soil/pkg/gw2/check/alliance"
	"github.com/funtimecoding/soil/pkg/gw2/check/alliance/option"
	gw2Constant "github.com/funtimecoding/soil/pkg/gw2/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/environment"
	gogw2Constant "github.com/funtimecoding/soil/pkg/tool/gogw2/constant"
	"path/filepath"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gogw2Constant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gogw2Constant.Identity)
			a.Instrument(s)
			a.String(argumentConstant.Tag, "", "Guild tag")
			a.Parse()
			o := option.New()
			o.Home = system.Home()
			o.Temporary = filepath.Join(
				system.WorkDirectory(),
				systemConstant.Temporary,
			)
			o.Path = fmt.Sprintf("%s\\AppData\\Local\\ArcdpsLogManager", o.Home)
			o.Tag = a.GetString(argumentConstant.Tag)

			if o.Tag == "" {
				o.Tag = environment.Required(gw2Constant.AllianceEnvironment)
			}

			o.EndangeredCutoff = environment.Required(
				gw2Constant.EndangeredCutoffEnvironment,
			)
			o.Team = environment.Required(gw2Constant.TeamEnvironment)
			o.LinkStartDate = environment.Required(
				gw2Constant.LinkStartDateEnvironment,
			)
			alliance.Log(gw2.NewEnvironment(), o)
		},
	)
}
