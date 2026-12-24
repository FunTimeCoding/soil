package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/module_graph"
	"github.com/funtimecoding/soil/pkg/source/unit/kind_tester"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"testing"
)

func TestIndexWithGraphAnswersOverGivenGraph(t *testing.T) {
	directory := kind_tester.New(t).Module()
	g := module_graph.Build(warm_forest.New(), directory)
	system_tester.New(t).Write(directory, "three/three.go", "package three\n")
	w := index.New(
		t.TempDir(),
		warm_forest.New(),
		directory,
		index.WithGraph(g),
	)
	assert.True(t, w.Reaches("example/two"))
	assert.False(t, w.Reaches("example/three"))
	assert.True(
		t,
		index.New(t.TempDir(), warm_forest.New(), directory).Reaches(
			"example/three",
		),
	)
}
