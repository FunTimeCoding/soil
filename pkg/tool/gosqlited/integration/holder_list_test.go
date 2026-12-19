//go:build local

package integration

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system/run"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/holder_list"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/holder"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestHolderListNamesProcessHoldingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "held.sqlite")
	assert.FatalOnError(t, os.WriteFile(path, nil, 0o600))
	p := run.New().Begin(t.Context(), "tail", "-f", path)
	t.Cleanup(
		func() {
			assert.FatalOnError(t, p.Signal(os.Kill))
			assert.Error(t, p.Wait())
		},
	)
	var held []*holder.Holder

	for range 50 {
		v, e := holder_list.New().Holding(t.Context(), path)
		assert.FatalOnError(t, e)

		if len(v) > 0 {
			held = v

			break
		}

		time.Sleep(20 * time.Millisecond)
	}

	assert.Count(t, 1, held)

	for _, h := range held {
		assert.String(t, "tail", h.Command)
		assert.True(t, h.Process > 0)
	}
}

func TestHolderListEmptyForFileNobodyHolds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "free.sqlite")
	assert.FatalOnError(t, os.WriteFile(path, nil, 0o600))
	v, e := holder_list.New().Holding(t.Context(), path)
	assert.FatalOnError(t, e)
	assert.Count(t, 0, v)
}

func TestHolderListLeavesOwnProcessOut(t *testing.T) {
	path := filepath.Join(t.TempDir(), "own.sqlite")
	assert.FatalOnError(t, os.WriteFile(path, nil, 0o600))
	f, e := os.Open(path)
	assert.FatalOnError(t, e)
	defer errors.LogClose(f)
	v, g := holder_list.New().Holding(t.Context(), path)
	assert.FatalOnError(t, g)
	assert.Count(t, 0, v)
}
