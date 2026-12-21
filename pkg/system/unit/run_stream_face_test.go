package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/system/run"
	"github.com/funtimecoding/soil/pkg/system/run/stream/mock_stream"
	"testing"
)

func TestStreamAndItsMockShareFace(t *testing.T) {
	s := run.New().Stream(t.Context(), "true")
	assert.NoError(t, s.Wait())
	m := mock_stream.New(nil, false, nil)
	defer m.Close()
	faces := []face.Stream{s, m}
	assert.Count(t, 2, faces)
}
