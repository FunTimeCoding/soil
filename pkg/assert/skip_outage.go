package assert

import (
	"github.com/funtimecoding/soil/pkg/errors/connection"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"testing"
)

func SkipOutage(
	t testing.TB,
	e error,
) {
	if connection.Classify(e) != nil || unavailable.Is(e) {
		t.Helper()
		t.Skip(e)
	}
}
