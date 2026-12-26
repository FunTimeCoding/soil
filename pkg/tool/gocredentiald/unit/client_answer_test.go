package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/unit/client_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/unit/database_tester"
	"testing"
)

func TestClientReadsHostEntryPassword(t *testing.T) {
	c := client_tester.New(t, base.New(t, database_tester.New(t).Write()))
	assert.NoError(t, c.Reachable(t.Context()))
	entries, e := c.ListHostEntries(t.Context(), "forge.example")
	assert.NoError(t, e)
	assert.Count(t, 1, entries)
	assert.String(t, "Forge", entries[0].Title)
	assert.String(t, "alfa", entries[0].User)
	password, f := c.GetEntryPassword(t.Context(), entries[0].Identifier)
	assert.NoError(t, f)
	assert.String(t, "hunter2", password)
}

func TestClientHostWithSchemeValidation(t *testing.T) {
	s := base.New(t, database_tester.New(t).Write())
	_, e := client_tester.New(t, s).ListHostEntries(
		t.Context(),
		"https://forge.example",
	)
	assert.True(t, validation.Is(e))
	assert.Count(t, 0, s.Reporter.Events())
}

func TestClientUnknownEntryPasswordNotFound(t *testing.T) {
	s := base.New(t, database_tester.New(t).Write())
	_, e := client_tester.New(t, s).GetEntryPassword(
		t.Context(),
		"00000000000000000000000000000000",
	)
	assert.True(t, not_found.Is(e))
	assert.Count(t, 0, s.Reporter.Events())
}
