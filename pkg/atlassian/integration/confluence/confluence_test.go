//go:build local

package confluence

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"testing"
)

func TestUserAndSpacesRead(t *testing.T) {
	c := confluence.NewEnvironment()
	defer c.Close()
	u, e := c.User(t.Context())
	assert.FatalOnError(t, e)
	assert.NotNil(t, u)
	spaces, f := c.Spaces(t.Context())
	assert.FatalOnError(t, f)
	assert.NotEmpty(t, spaces)
}

func TestMissingPageIsNotFound(t *testing.T) {
	owned := confluence.NewEnvironment()
	defer owned.Close()
	_, e := owned.Page(t.Context(), "999999999999")
	assert.True(t, not_found.Is(e))
}
