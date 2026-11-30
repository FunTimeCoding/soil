package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system"
	"testing"
)

func TestResolvePathJoinsRelative(t *testing.T) {
	assert.String(t, "/alfa/bravo", system.ResolvePath("/alfa", "bravo"))
}

func TestResolvePathKeepsAbsolute(t *testing.T) {
	assert.String(t, "/charlie", system.ResolvePath("/alfa", "/charlie"))
}

func TestResolvePathCleansAbsolute(t *testing.T) {
	assert.String(t, "/charlie", system.ResolvePath("/alfa", "/charlie/"))
}
