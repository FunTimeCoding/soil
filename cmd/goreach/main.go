package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/source/inventory"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/terminal"
	goclaudeConstant "github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"github.com/funtimecoding/soil/pkg/tool/goreach"
	goreachConstant "github.com/funtimecoding/soil/pkg/tool/goreach/constant"
	"os"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, goreachConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(goreachConstant.Identity)
			a.Instrument(s)
			a.String(
				goreachConstant.Transcript,
				"",
				"Transcript to read instead of the session's, a .jsonl path",
			)
			a.Boolean(
				goreachConstant.Documents,
				false,
				"Also print the directories of changed files that are not Go, for golint",
			)
			a.Boolean(
				goreachConstant.Tags,
				false,
				"Print the repository's custom build tags comma-joined, for golangci-lint",
			)
			a.String(
				argumentConstant.Root,
				"",
				"Repository root, discovered upward from the working directory when empty",
			)
			a.Parse()
			t := terminal.New(s)
			root, _, f := lint.Root(
				a.GetString(argumentConstant.Root),
				system.WorkDirectory(),
			)

			if f != nil {
				t.Exitf("%s\n", f)
			}

			if a.GetBoolean(goreachConstant.Tags) {
				console.Format("%s\n", goreach.Tags(root))

				return
			}

			home, g := os.UserHomeDir()

			if g != nil {
				t.Exitf("%s\n", g)
			}

			transcript, e := goreach.TranscriptPath(
				x,
				a.GetString(goreachConstant.Transcript),
				a.Positionals(),
				environment.Optional(
					goclaudeConstant.SessionIdentifierEnvironment,
				),
				home,
			)

			if e != nil {
				t.Exitf("%s\n", e)
			}

			h := goreach.Run(
				x,
				inventory.LoadOptional(inventory.DefaultPath(system.Home())),
				root,
				transcript,
				a.GetBoolean(goreachConstant.Documents),
			)

			if h != nil {
				t.Exitf("%s\n", h)
			}
		},
	)
}
