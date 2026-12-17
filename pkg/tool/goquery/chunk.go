package goquery

import (
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goquery/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/face"
	"github.com/spf13/cobra"
	"path/filepath"
)

func chunk(
	work string,
	home string,
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var snapshot, compare, restructure bool
	result := &cobra.Command{
		Use:   "chunk [file]",
		Short: "Diagnose how a file chunks; exit 1 if a chunk is too big or --restructure changed words",
		Args:  cobra.ExactArgs(1),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			path := system.ResolvePath(work, arguments[0])
			body := system.MustReadFile(filepath.Dir(path), filepath.Base(path))
			failed := printPreview(o.Context(), c, t, filepath.Base(path), body) > 0

			if snapshot {
				system.SaveFile(snapshotPath(home, path, true), body)
			}

			if compare || restructure {
				changed := compareSnapshot(t, home, path, body)

				if restructure && changed > 0 {
					failed = true
				}
			}

			if failed {
				t.Exit(1)
			}
		},
	}
	result.Flags().BoolVar(
		&snapshot,
		constant.SnapshotFlag,
		false,
		"Store the file as it is now, to compare against after editing",
	)
	result.Flags().BoolVar(
		&compare,
		constant.CompareFlag,
		false,
		"Report words added and removed per section since the snapshot",
	)
	result.Flags().BoolVar(
		&restructure,
		constant.RestructureFlag,
		false,
		"Compare, and exit 1 if any body word was added or removed",
	)

	return result
}
