package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/claude/permission/scratch"
	"testing"
)

func TestScratchRootsIncludeEachDirectory(t *testing.T) {
	assert.Strings(
		t,
		[]string{"/srv/alfa/tmp", "/srv/bravo/tmp", "/srv/charlie/tmp"},
		scratch.Roots("/srv/alfa", []string{"/srv/bravo", "/srv/charlie"}),
	)
}
