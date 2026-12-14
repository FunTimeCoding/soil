package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/option"
	"testing"
)

func TestModelContextServerMountedOnceServed(t *testing.T) {
	s := model_context_server.New(t, option.New(""))
	assert.False(t, s.Mounted())
	s.Serve(func(*guard.Mux) {})
	assert.True(t, s.Mounted())
}

func TestModelContextServerSecondServePanics(t *testing.T) {
	s := model_context_server.New(t, option.New(""))
	s.Serve(func(*guard.Mux) {})
	assert.PanicContains(
		t,
		"served twice",
		func() { s.Serve(func(*guard.Mux) {}) },
	)
}
