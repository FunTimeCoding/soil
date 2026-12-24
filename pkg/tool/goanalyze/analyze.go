package goanalyze

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"github.com/funtimecoding/soil/pkg/tool/goanalyze/option"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
)

func Analyze(o *option.Analyze) (*output.Results, error) {
	patterns := analyzedPatterns(o)
	loadedPatterns := patterns

	if whole(o, patterns) {
		loadedPatterns = resolve.IncludeMainModule(patterns)
	}

	snapshot := index.New(
		o.Index,
		warm_forest.New(),
		o.Root,
		index.WithKinds(Kinds()...),
	)
	source := load_source.New(nil)
	raw, reported, e := load(
		o.Root,
		snapshot.Graph().Tags,
		patterns,
		loadedPatterns,
		source,
	)

	if e != nil {
		return nil, e
	}

	return AnalyzeLoaded(o, raw, source, reported, snapshot), nil
}
