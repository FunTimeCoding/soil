package unreached_function

import (
	"github.com/funtimecoding/soil/pkg/assert"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/lint/integration/unreached_function/unreached_tester"
	"strings"
	"testing"
)

func TestUnreachedGroupsPerFileWholeAndPartly(t *testing.T) {
	files := unreached_tester.Run(t, nil, nil)
	assert.Count(t, 5, files)
	assert.String(t, "pkg/downstream/downstream.go", files[0].Path)
	assert.True(t, files[0].Whole)
	assert.String(t, "pkg/kept/kept.go", files[1].Path)
	assert.False(t, files[1].Whole)
	assert.Strings(t, []string{"pkg/kept.Pilot"}, files[1].Kept)
	assert.String(t, "pkg/unused/kind.go", files[2].Path)
	assert.False(t, files[2].Whole)
	assert.Strings(
		t,
		[]string{
			"pkg/unused.Kind.Name",
			"pkg/unused.Kind.Set",
			"pkg/unused.Orphan",
		},
		files[2].Unreached,
	)
	assert.String(t, "pkg/unused/whole.go", files[3].Path)
	assert.True(t, files[3].Whole)
	assert.String(t, "pkg/used/mixed.go", files[4].Path)
	assert.False(t, files[4].Whole)
	assert.Strings(t, []string{"pkg/used.Partial"}, files[4].Unreached)
}

func TestUnreachedCountsDownstreamModuleAsCaller(t *testing.T) {
	files := unreached_tester.Run(t, []string{"testdata/src/bravo"}, nil)
	assert.Count(t, 4, files)

	for _, f := range files {
		assert.True(t, f.Path != "pkg/downstream/downstream.go")
		assert.False(t, strings.HasPrefix(f.Path, soil.ParentDirectory))
	}
}

func TestUnreachedKeepsToPaths(t *testing.T) {
	files := unreached_tester.Run(t, nil, []string{"pkg/unused"})
	assert.Count(t, 2, files)
	assert.String(t, "pkg/unused/kind.go", files[0].Path)
	assert.String(t, "pkg/unused/whole.go", files[1].Path)
}
