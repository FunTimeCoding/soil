package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/base_directory"
	"testing"
)

func TestBaseDirectoryParseSkipsBlankEntries(t *testing.T) {
	assert.Strings(
		t,
		[]string{"doc/ai", "pkg/tool"},
		base_directory.Parse(" doc/ai, ,pkg/tool ,"),
	)
}

func TestBaseDirectoryParseOfNothingIsEmpty(t *testing.T) {
	assert.Integer(t, 0, len(base_directory.Parse("")))
}
