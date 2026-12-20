package commit

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/vfs/layer"
	"strings"
)

func (s *Service) compiles(
	v *view.View,
	l *layer.Layer,
	directory string,
	roots []string,
) *output.Results {
	overlay := l.Overlay()
	var touched []string

	for path := range overlay {
		if strings.HasSuffix(path, soil.GoExtension) {
			touched = append(touched, path)
		}
	}

	if len(touched) == 0 {
		return nil
	}

	result := output.NewResultsWithDirectory(directory)

	for _, root := range roots {
		g := v.Snapshot(root).Graph()
		patterns := reachDirectories(g, root, touched)

		if len(patterns) == 0 {
			continue
		}

		o := option.New(root, g.Tags)
		o.Overlay = overlay
		o.TestVariants = true
		loaded, _, e := resolve.Load(o, patterns...)

		if e != nil {
			addCompileFailure(result, "", e.Error())

			continue
		}

		for _, p := range loaded {
			for _, f := range packageFailures(p) {
				addCompileFailure(result, f.Pos, f.Msg)
			}
		}
	}

	if !HasUnfixed(result) {
		return nil
	}

	return result
}
