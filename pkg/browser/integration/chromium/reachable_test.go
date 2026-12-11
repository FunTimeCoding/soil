//go:build browser

package chromium

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/integration/chromium/base"
	"testing"
)

func TestReachableAnswersWhileBrowserRuns(t *testing.T) {
	s := base.New(t)
	assert.FatalOnError(t, s.Client.Reachable(context.Background()))
}
