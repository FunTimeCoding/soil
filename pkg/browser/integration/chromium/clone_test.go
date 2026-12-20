//go:build browser

package chromium

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/integration/chromium/base"
	"runtime"
	"testing"
)

func TestBrowserRestartLeavesNoCodeSignClone(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("code sign clones are a macOS mechanism")
	}

	s := base.New(t)
	before := s.CloneCount()
	s.Stop()
	s.Start(t.Context())
	s.Stop()
	assert.Integer(t, before, s.CloneCount())
}
