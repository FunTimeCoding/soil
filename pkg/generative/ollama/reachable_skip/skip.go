package reachable_skip

import (
	"github.com/funtimecoding/soil/pkg/generative/ollama"
	"sync"
	"testing"
)

var shared = sync.OnceValue(func() *reachability { return &reachability{} })

func Skip(t *testing.T) {
	t.Helper()

	if !shared().Reachable(t.Context()) {
		c := ollama.NewEnvironment()
		defer c.Close()
		t.Skipf("embed host unreachable: %s", c.Locator())
	}
}
