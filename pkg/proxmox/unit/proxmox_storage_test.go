package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/proxmox/unit/proxmox_server"
	"testing"
)

func TestStorageStatusFilled(t *testing.T) {
	s := proxmox_server.New(t)
	s.RespondMessage("/nodes/alfa/status", "200 OK", `{"data":{}}`)
	s.RespondMessage(
		"/nodes/alfa/storage/bravo/status",
		"200 OK",
		`{"data":{"type":"dir","content":"iso,snippets","enabled":1}}`,
	)
	c := s.Client()
	n, e := c.Node(t.Context(), "alfa")
	assert.NoError(t, e)
	result, e := c.Storage(t.Context(), n, "bravo")
	assert.NoError(t, e)
	assert.String(t, "alfa", result.Node)
	assert.String(t, "bravo", result.Name)
	assert.String(t, "dir", result.Type)
	assert.String(t, "iso,snippets", result.Content)
}

func TestMissingStorageNotFound(t *testing.T) {
	s := proxmox_server.New(t)
	s.RespondMessage("/nodes/alfa/status", "200 OK", `{"data":{}}`)
	s.RespondMessage(
		"/nodes/alfa/storage/bravo/status",
		"500 storage 'bravo' does not exist",
		"",
	)
	c := s.Client()
	n, e := c.Node(t.Context(), "alfa")
	assert.NoError(t, e)
	_, e = c.Storage(t.Context(), n, "bravo")
	assert.True(t, not_found.Is(e))
}
