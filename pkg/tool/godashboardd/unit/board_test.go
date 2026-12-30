package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/unit/board_tester"
	"testing"
)

func TestLoad(t *testing.T) {
	b := board_tester.Read("board.yaml")
	assert.String(t, "prometheus.example", b.Connection.Prometheus.Host)
	assert.Integer(t, 2, len(b.Top))
	assert.String(t, "monitoring", b.Top[0].Name)
	assert.String(t, "Monitor", b.Top[0].Sections[0].Name)
	assert.Integer(t, 2, len(b.Top[0].Sections[0].Entries))
	e := b.Top[0].Sections[0].Entries[0]
	assert.String(t, "Prometheus", e.Label)
	assert.String(t, "https://prometheus.example", e.Link)
	assert.String(t, "prometheus.png", e.Icon)
	assert.Integer(t, 2, b.Tail.Columns)
	assert.Integer(t, 2, len(b.Tail.Sections))
	assert.String(t, "", b.Tail.Sections[1].Name)
	assert.Integer(t, 7, len(b.Entries()))
}
