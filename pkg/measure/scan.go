package measure

import (
	"github.com/funtimecoding/soil/pkg/git"
	"github.com/funtimecoding/soil/pkg/measure/classifier"
	"github.com/funtimecoding/soil/pkg/measure/constant"
	"github.com/funtimecoding/soil/pkg/measure/file"
	"github.com/funtimecoding/soil/pkg/measure/option"
	"github.com/funtimecoding/soil/pkg/measure/registry"
	"github.com/funtimecoding/soil/pkg/measure/result"
	"github.com/funtimecoding/soil/pkg/source"
	"github.com/funtimecoding/soil/pkg/vfs/warm_tree"
	"path/filepath"
)

func Scan(
	o *option.Measure,
	r *registry.Registry,
) *result.Result {
	out := result.New()
	skipped := git.PatternMatcher(
		git.ParseLines(
			append(append([]string{}, constant.DefaultSkips...), o.Skips...),
		),
	)

	for _, root := range o.Paths {
		t := warm_tree.New(root)

		for _, relative := range files(t, skipped) {
			path := filepath.Join(root, filepath.FromSlash(relative))
			b, e := t.ReadFile(relative)

			if e != nil || isBinary(b) {
				out.AddSkipped(path)

				continue
			}

			content := string(b)

			if source.IsGeneratedHeader(content) {
				continue
			}

			l := r.ByPath(path)

			if l == nil {
				l = r.ByShebang(firstLine(content))
			}

			if l == nil {
				out.AddUnplaced(path)

				continue
			}

			out.Add(file.New(path, l.Name, classifier.New(l).Classify(content)))
		}
	}

	return out
}
