package main

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/build"
	"github.com/funtimecoding/soil/pkg/console"
	gitlabConstant "github.com/funtimecoding/soil/pkg/gitlab/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goupload"
	gouploadConstant "github.com/funtimecoding/soil/pkg/tool/goupload/constant"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gouploadConstant.Identity)
			defer func() { s.Flush(recover()) }()
			headerDefault := ""

			if v := environment.Optional(gitlabConstant.JobToken); v != "" {
				headerDefault = fmt.Sprintf(
					"%s=%s",
					gitlabConstant.JobTokenHeader,
					v,
				)
			}

			a := argument.NewInstance(gouploadConstant.Identity)
			a.Instrument(s)
			a.String(
				argumentConstant.Locator,
				environment.Optional(gitlabConstant.InterfaceLocator),
				"GitLab API base URL",
			)
			a.String(
				argumentConstant.Project,
				environment.Optional(gitlabConstant.ProjectIdentifier),
				"Project ID to update to",
			)
			a.String(
				argumentConstant.Tag,
				environment.Optional(gitlabConstant.CommitTag),
				"Git tag",
			)
			a.String(
				argumentConstant.Header,
				headerDefault,
				"Header for authentication in key=value format",
			)
			a.Parse()
			locator := a.Required(argumentConstant.Locator)
			console.Format("Locator: %s\n", locator)
			project := a.Required(argumentConstant.Project)
			console.Format("Project: %s\n", project)
			tag := a.Required(argumentConstant.Tag)
			console.Format("Tag: %s\n", tag)
			e := goupload.Run(
				x,
				system.WorkDirectory(),
				locator,
				project,
				tag,
				build.Headers(a.GetString(argumentConstant.Header)),
			)

			if e != nil {
				terminal.New(s).Exitf("%s\n", e)
			}
		},
	)
}
