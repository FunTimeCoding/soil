package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/source"
	"testing"
)

func TestTestdataPathDirectFile(t *testing.T) {
	assert.True(t, source.IsTestdataPath("pkg/lint/testdata/src/example.go"))
}

func TestTestdataPathRootFile(t *testing.T) {
	assert.True(t, source.IsTestdataPath("testdata/example.go"))
}

func TestTestdataPathOutside(t *testing.T) {
	assert.Boolean(
		t,
		false,
		source.IsTestdataPath("pkg/lint/unit/lint_check_test.go"),
	)
}

func TestTestdataPathFileNamedTestdataOutside(t *testing.T) {
	assert.Boolean(t, false, source.IsTestdataPath("pkg/lint/testdata"))
}

func TestTestdataPathPrefixedSegmentOutside(t *testing.T) {
	assert.Boolean(
		t,
		false,
		source.IsTestdataPath("pkg/lint/testdata_old/example.go"),
	)
}
