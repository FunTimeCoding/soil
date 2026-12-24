package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/unit/save_tester"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/unit/service_tester"
	"testing"
)

func TestPathReferencesUnderPrefixOncePerMemory(t *testing.T) {
	o := service_tester.New(t)
	alfa, e := o.Service().CreateMemory(
		t.Context(),
		save_tester.Content(
			"alfa",
			"Run `tmp/_session/alfa-2026-11-01/probe.go`, again `tmp/_session/alfa-2026-11-01/probe.go`, then read `doc/runbook.md`.",
		),
	)
	assert.NoError(t, e)
	_, f := o.Service().CreateMemory(
		t.Context(),
		save_tester.Content("bravo", "Nothing under tmp here, `doc/x.md`."),
	)
	assert.NoError(t, f)
	sourced := save_tester.Content(
		"charlie",
		"Run `tmp/_session/charlie-2026-11-03/probe.go`.",
	)
	sourced.Scope = "canon"
	sourced.ProvenanceFile = "doc/canon.yaml"
	charlie, h := o.Service().CreateMemory(t.Context(), sourced)
	assert.NoError(t, h)
	assert.String(t, "doc/canon.yaml", charlie.ProvenanceFile)
	references, g := o.Service().PathReferences(
		t.Context(),
		[]string{"tmp/", "../soil/tmp/"},
	)
	assert.NoError(t, g)
	assert.Count(t, 1, references)
	assert.Integer(t, alfa.Identifier, references[0].Identifier)
	assert.String(t, "alfa", references[0].Name)
	assert.String(
		t,
		"tmp/_session/alfa-2026-11-01/probe.go",
		references[0].Path,
	)
}
