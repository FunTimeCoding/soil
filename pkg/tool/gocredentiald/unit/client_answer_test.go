package unit

import (
	"context"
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
	assert.FatalOnError(t, c.Reachable(context.Background()))
	entries, e := c.ListHostEntries(context.Background(), "forge.example")
	assert.FatalOnError(t, e)
	assert.Count(t, 1, entries)
	assert.String(t, "Forge", entries[0].Title)
	assert.String(t, "alfa", entries[0].User)
	password, f := c.GetEntryPassword(
		context.Background(),
		entries[0].Identifier,
	)
	assert.FatalOnError(t, f)
	assert.String(t, "hunter2", password)
}

func TestClientHostWithSchemeValidation(t *testing.T) {
	s := base.New(t, database_tester.New(t).Write())
	_, e := client_tester.New(t, s).ListHostEntries(
		context.Background(),
		"https://forge.example",
	)
	assert.True(t, validation.Is(e))
	assert.Count(t, 0, s.Reporter.Events())
}

func TestClientUnknownEntryPasswordNotFound(t *testing.T) {
	s := base.New(t, database_tester.New(t).Write())
	_, e := client_tester.New(t, s).GetEntryPassword(
		context.Background(),
		"00000000000000000000000000000000",
	)
	assert.True(t, not_found.Is(e))
	assert.Count(t, 0, s.Reporter.Events())
}
