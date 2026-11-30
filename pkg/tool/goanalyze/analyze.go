package goanalyze

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/tool/goanalyze/option"
)

func Analyze(o *option.Analyze) (*output.Results, error) {
	patterns := analyzedPatterns(o)
	loadedPatterns := patterns

	if whole(o, patterns) {
		loadedPatterns = resolve.WithMainModule(patterns)
	}

	raw, reported, e := load(o.Root, patterns, loadedPatterns)

	if e != nil {
		return nil, e
	}

	return AnalyzeLoaded(
		o,
		raw,
		reported,
		index.New(o.Index, o.Root, Kinds()...),
	), nil
}
