package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/client_configuration"
	"testing"
)

func TestWithoutExtendedDropsExtendingNames(t *testing.T) {
	assert.Any(
		t,
		[]string{"alfa", "bravo"},
		client_configuration.WithoutExtended(
			[]string{"alfa", "alfa-admin", "bravo"},
		),
	)
}

func TestWithoutExtendedKeepsUnrelatedNames(t *testing.T) {
	assert.Any(
		t,
		[]string{"alfa", "bravo"},
		client_configuration.WithoutExtended([]string{"alfa", "bravo"}),
	)
}
