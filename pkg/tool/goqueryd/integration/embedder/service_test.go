//go:build local

package embedder

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/integration/embedder_tester"
	"testing"
)

func TestGoquerydEmbedsWholeManual(t *testing.T) {
	v := embedder_tester.New(t).Service()
	assert.String(
		t,
		"",
		v.PushDocument(
			t.Context(),
			"manual",
			"manual.txt",
			fixture.Read(systemConstant.LimitPath, "manual.txt"),
			nil,
		),
	)
	assert.Integer(t, 3, v.Status().TotalEmbeddings)
}

func TestGoquerydRefusesDenseChunkItself(t *testing.T) {
	v := embedder_tester.New(t).Service()
	v.PushDocument(
		t.Context(),
		"dense",
		"dense.md",
		fixture.Read(systemConstant.LimitPath, "dense.md"),
		nil,
	)
	failed, e := v.Service().Failed(t.Context(), "")
	assert.NoError(t, e)
	assert.Count(t, 1, failed)
	assert.StringContains(t, "over the embedder's window", failed[0].Reason)
}
