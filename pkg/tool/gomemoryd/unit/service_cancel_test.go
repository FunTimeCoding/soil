package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/unit/save_tester"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/unit/service_tester"
	"testing"
)

func TestMemoryOfCallerGoneStillReachesIndex(t *testing.T) {
	o := service_tester.New(t)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := o.Service().CreateMemory(x, save_tester.Scoped("retry policy", ""))
	assert.FatalOnError(t, e)
	assert.Count(t, 1, o.Indexer.Pushed)
	assert.Count(t, 0, o.Reporter.Events())
}
