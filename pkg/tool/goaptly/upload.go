package goaptly

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/system/linux/debian"
	"github.com/funtimecoding/soil/pkg/system/linux/debian/aptly/face"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goaptly/constant"
	"github.com/spf13/cobra"
	"path/filepath"
	"slices"
	"strings"
)

func upload(
	c face.AptlyClient,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   "upload [file]",
		Short: "Upload a deb package and add it to a repository",
		Args:  cobra.ExactArgs(1),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			repository, e := o.Flags().GetString(constant.RepositoryFlag)
			cobra.CheckErr(e)
			force, f := o.Flags().GetBool(constant.ForceFlag)
			cobra.CheckErr(f)
			skipHeld, g := o.Flags().GetBool(constant.SkipHeldFlag)
			cobra.CheckErr(g)

			if skipHeld {
				p := debian.ReadControl(arguments[0])
				held, h := c.Versions(o.Context(), repository, p.Package)
				t.EmitDone(h)

				if slices.Contains(held, p.Version) {
					t.Line(
						fmt.Sprintf(
							"%s %s is already held in %s",
							p.Package,
							p.Version,
							repository,
						),
					)

					return
				}
			}

			name := filepath.Base(arguments[0])
			directory := strings.TrimSuffix(name, filepath.Ext(name))
			t.EmitDone(c.Upload(o.Context(), directory, arguments[0]))
			t.EmitDone(
				c.AddToRepository(o.Context(), repository, directory, force),
			)
		},
	}
	result.Flags().String(
		constant.RepositoryFlag,
		constant.DefaultRepository,
		"Repository to add the package to",
	)
	result.Flags().Bool(
		constant.ForceFlag,
		false,
		"Replace a package of the same name and version",
	)
	result.Flags().Bool(
		constant.SkipHeldFlag,
		false,
		"Skip a package whose name and version the repository already holds",
	)

	return result
}
