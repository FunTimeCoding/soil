package preposition_name

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/preposition_name"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/lint/face"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/lint/types/preposition_finding"
	"golang.org/x/tools/go/packages"
	"testing"
)

func TestPrepositionNameFindingFacts(t *testing.T) {
	found := map[string]*preposition_finding.Finding{}
	testutil.AnalyzeFaces(
		t,
		testutil.PrepareTestPackage(t, "testdata/src/fact"),
		func(
			p *packages.Package,
			_ *output.Results,
			faces *face.Set,
		) {
			for _, f := range preposition_name.Findings(p, faces) {
				found[f.Name] = f
			}
		},
	)

	for _, c := range []findingCase{
		{"RetryAfter", "after", "constant", "production", `"retry-after"`},
		{"SentTo", "to", "field", "production", "string `json:\"to\"`"},
		{"EntryByName", "by", "interface_method", "production", "func(name string) *Entry"},
		{"CopyFor", "for", "method", "production", "func(name string) *Entry"},
		{"ListOf", "of", "function", "production", "func(v []string) []string"},
		{"itemsOf", "of", "local", "production", "[]string"},
		{"doneAfter", "after", "local", "test", "[]string"},
		{"FailFor", "for", "function", "mock", "func(name string) string"},
		{"PlaceIn", "in", "function", "support", "func(directory string) string"},
	} {
		f, okay := found[c.name]

		if !okay {
			t.Fatalf("%s not found", c.name)
		}

		assert.String(t, c.word, f.Word)
		assert.String(t, c.kind, string(f.Kind))
		assert.String(t, c.scope, string(f.Scope))
		assert.String(t, c.detail, f.Detail)
	}

	assert.Boolean(t, true, found["ListOf"].Exported)
	assert.Boolean(t, false, found["itemsOf"].Exported)
}
