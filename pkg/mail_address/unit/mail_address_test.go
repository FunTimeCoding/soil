package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/mail_address"
	"testing"
)

func TestLocalPartBeforeAt(t *testing.T) {
	assert.String(t, "alfa", mail_address.LocalPart("alfa@example.org"))
}

func TestLocalPartKeepsFirstAtOnly(t *testing.T) {
	assert.String(
		t,
		"bravo",
		mail_address.LocalPart("bravo@charlie@example.org"),
	)
}

func TestLocalPartWithoutAtIsWhole(t *testing.T) {
	assert.String(t, "delta", mail_address.LocalPart("delta"))
}
