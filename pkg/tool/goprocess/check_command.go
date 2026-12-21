package goprocess

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/types/procfile_entry"
	"github.com/spf13/cobra"
	"sort"
)

func checkCommand(
	work string,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   "check",
		Short: "Validate Procfile and show entries",
		Run: func(
			m *cobra.Command,
			_ []string,
		) {
			procfilePath, e := m.Flags().GetString("file")
			errors.Panic(e)
			entries, f := procfile_entry.Parse(
				system.ResolvePath(work, procfilePath),
			)

			if f != nil {
				t.EmitDone(f)

				return
			}

			names := make([]string, len(entries))

			for i, entry := range entries {
				names[i] = entry.Name
			}

			sort.Strings(names)
			t.EmitValue(names, nil)
		},
	}
}
