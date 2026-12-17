package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/git"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gohook"
	gohookConstant "github.com/funtimecoding/soil/pkg/tool/gohook/constant"
	"os"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gohookConstant.Identity)
			defer func() { s.Flush(recover()) }()
			t := terminal.New(s)
			root := git.FindDirectory()

			if root == "" {
				t.Exitf(
					"no repository found above %s\n",
					system.WorkDirectory(),
				)
			}

			input := func() string {
				if system.IsTerminal() {
					return ""
				}

				return string(system.ReadAll(os.Stdin))
			}
			o := gohook.New(root, input, t)
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, gohookConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
