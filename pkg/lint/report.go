package lint

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/installed"
	"github.com/funtimecoding/soil/pkg/lint/option"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
)

func Report(
	x context.Context,
	name string,
	root string,
	o *option.Lint,
) *output.Results {
	repo, empty := Walk(root, o)
	c := loadConfiguration(repo.Root)
	o.Registries = c.Registries
	o.ReflowSkips = c.Reflow.Skip
	r := output.NewResultsWithDirectory(repo.Root)
	r.Header = HeaderLine(name, repo.Root, scopeDetail(o, repo.Paths))

	for _, p := range empty {
		if !InScope(o, p) {
			continue
		}

		if !o.Fix {
			r.AddConcern(
				concern.NewFile("empty_directory", "empty directory", p, false),
			)

			continue
		}

		if removeEmptyDirectory(repo.Absolute(p)) {
			r.AddConcern(
				concern.NewFile(
					"empty_directory",
					"removed empty directory",
					p,
					true,
				),
			)
		}
	}

	var removals []string

	for _, p := range repo.Paths {
		if !InScope(o, p) || o.Skipped(p) {
			continue
		}

		if stat, e := fs.Stat(repo.Files, p); e == nil && stat.Size() == 0 {
			if o.Fix {
				removals = append(removals, p)
				r.AddConcern(
					concern.NewFile(
						"empty_file",
						"removed empty file",
						p,
						true,
					),
				)
			} else {
				r.AddConcern(
					concern.NewFile("empty_file", "empty file", p, false),
				)
			}

			continue
		}

		if isKnownBinaryExtension(p) {
			continue
		}

		if IsExecutable(vfs.ReadString(repo.Files, p)) {
			if o.Fix {
				removals = append(removals, p)
				r.AddConcern(
					concern.NewFile(
						constant.StrayBinaryKey,
						"removed stray binary",
						p,
						true,
					),
				)
			} else {
				r.AddConcern(
					concern.NewFile(
						constant.StrayBinaryKey,
						constant.StrayBinaryText,
						p,
						false,
					),
				)
			}
		}
	}

	fixes := Check(x, repo, o, r)

	for _, p := range removals {
		path := repo.Absolute(p)
		fixes.GuardContent(path, []byte(vfs.ReadString(repo.Files, p)))
		fixes.Remove(path)
	}

	if o.Fix && o.Layer == nil {
		commitFixes(fixes, o, r)
	}

	if len(o.Scopes) == 0 {
		for _, c := range installed.Check(x, repo.Root) {
			r.AddConcern(c)
		}
	}

	return r
}
