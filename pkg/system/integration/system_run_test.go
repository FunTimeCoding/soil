package integration

import (
	"github.com/funtimecoding/soil/pkg/system"
	"testing"
)

func TestSystemRun(t *testing.T) {
	system.Run(t.Context(), "ls")
}
