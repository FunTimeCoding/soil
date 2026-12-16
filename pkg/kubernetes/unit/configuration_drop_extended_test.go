package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/client_configuration"
	"testing"
)

func TestDropExtendedDropsExtendingNames(t *testing.T) {
	assert.Any(
		t,
		[]string{"alfa", "bravo"},
		client_configuration.DropExtended(
			[]string{"alfa", "alfa-admin", "bravo"},
		),
	)
}

func TestDropExtendedKeepsUnrelatedNames(t *testing.T) {
	assert.Any(
		t,
		[]string{"alfa", "bravo"},
		client_configuration.DropExtended([]string{"alfa", "bravo"}),
	)
}
