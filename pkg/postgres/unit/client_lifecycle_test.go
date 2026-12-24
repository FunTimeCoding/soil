package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/postgres"
	"testing"
)

func TestMalformedLocatorRefusedAtConstruction(t *testing.T) {
	_, e := postgres.New("postgres://alfa@%zz/bravo")
	assert.Error(t, e)
}

func TestClosedClientRefusesWithoutOpening(t *testing.T) {
	c, e := postgres.New("postgres://alfa@127.0.0.1:1/bravo")
	assert.NoError(t, e)
	c.Close()
	_, f := c.Query(t.Context(), "SELECT 1")
	assert.StringContains(t, "postgres client is closed", f.Error())
	assert.StringContains(
		t,
		"postgres client is closed",
		c.Reachable(t.Context()).Error(),
	)
}
