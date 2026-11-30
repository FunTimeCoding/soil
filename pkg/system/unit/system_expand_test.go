package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system"
	"testing"
)

func TestExpandReplacesTilde(t *testing.T) {
	assert.String(t, "/home/alfa/bravo", system.Expand("/home/alfa", "~/bravo"))
}

func TestExpandKeepsPlainPath(t *testing.T) {
	assert.String(t, "/srv/bravo", system.Expand("/home/alfa", "/srv/bravo"))
}
