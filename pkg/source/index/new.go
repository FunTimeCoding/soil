package index

import (
	"github.com/funtimecoding/soil/pkg/source/constant"
	"github.com/funtimecoding/soil/pkg/source/index/generation"
	"github.com/funtimecoding/soil/pkg/source/index/store"
	"github.com/funtimecoding/soil/pkg/source/module_graph"
	"github.com/funtimecoding/soil/pkg/source/types/file_sum"
	"github.com/funtimecoding/soil/pkg/source/types/memo_entry"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"path/filepath"
	"time"
)

func New(
	directory string,
	trees *warm_forest.Forest,
	root string,
	o ...Option,
) *Snapshot {
	now := time.Now()
	current := generation.Open(directory, generationName(), now, ownedEntry)
	build := extractorFingerprint()
	generation.Open(
		filepath.Join(current, constant.IndexBuildDirectory),
		buildName(build),
		now,
		ownedEntry,
	)
	result := &Snapshot{
		root:  root,
		store: store.New(current),
		sums:  make(map[string]*file_sum.Sum),
		memo:  make(map[string]*memo_entry.Entry),
		build: build,
	}

	for _, p := range o {
		p(result)
	}

	if result.graph == nil {
		result.graph = module_graph.Build(trees, root)
	}

	return result
}
