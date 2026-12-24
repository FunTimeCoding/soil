package unreached_function

import (
	"github.com/funtimecoding/soil/pkg/go_mod"
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/unreached_function/option"
	"github.com/funtimecoding/soil/pkg/lint/unreached_function/unreached_file"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	resolveOption "github.com/funtimecoding/soil/pkg/source/resolve/option"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"golang.org/x/tools/go/packages"
	"path/filepath"
)

func Run(o *option.Unreached) ([]*unreached_file.File, error) {
	root, e := filepath.Abs(o.Root)

	if e != nil {
		return nil, e
	}

	directories := []string{root}

	for _, v := range o.Callers {
		d, f := filepath.Abs(v)

		if f != nil {
			return nil, f
		}

		directories = append(directories, d)
	}

	keep, e := keepList(root)

	if e != nil {
		return nil, e
	}

	t := o.Tags

	if t == nil {
		t = tags(directories)
	}

	l := resolveOption.New(root, t)
	l.Mode = packages.LoadAllSyntax | packages.NeedModule
	l.Strict = true

	if len(directories) > 1 {
		w, done, f := workspace(directories)

		if f != nil {
			return nil, f
		}

		defer done()
		l.Workspace = w
	}

	var patterns []string

	for _, d := range directories {
		patterns = append(
			patterns,
			join.Empty(
				go_mod.ReadDirectory(d).Module.Mod.Path,
				constant.ModulePatternSuffix,
			),
		)
	}

	loaded, _, e := resolve.Load(l, patterns...)

	if e != nil {
		return nil, e
	}

	return files(
		loaded,
		root,
		go_mod.ReadDirectory(root).Module.Mod.Path,
		o.Paths,
		keep,
		reached(loaded),
	), nil
}
