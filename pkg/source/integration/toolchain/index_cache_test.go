package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/unit/kind_tester"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"sync"
	"testing"
)

func TestWorkspaceReferencesAreSafeInParallel(t *testing.T) {
	w := index.New(t.TempDir(), warm_forest.New(), kind_tester.New(t).Module())
	var group sync.WaitGroup
	results := make([]any, 8)

	for i := range results {
		group.Go(
			func() {
				results[i] = w.References()
			},
		)
	}

	group.Wait()

	for _, r := range results {
		assert.True(t, r == results[0])
	}
}
