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

func TestPrepositionNameCountsReferencesAcrossPackages(t *testing.T) {
	var loaded []*packages.Package
	found := map[string]*preposition_finding.Finding{}
	testutil.AnalyzeFaces(
		t,
		testutil.PrepareTestPackage(t, "testdata/src/fact"),
		func(
			p *packages.Package,
			_ *output.Results,
			faces *face.Set,
		) {
			loaded = append(loaded, p)

			for _, f := range preposition_name.Findings(p, faces) {
				found[f.Name] = f
			}
		},
	)
	counts := preposition_name.References(loaded)
	assert.Integer(t, 3, counts[found["ListOf"].Position()])
	assert.Integer(t, 1, counts[found["EntryByName"].Position()])
	assert.Integer(t, 0, counts[found["CopyFor"].Position()])
	assert.Integer(t, 1, counts[found["itemsOf"].Position()])
}
