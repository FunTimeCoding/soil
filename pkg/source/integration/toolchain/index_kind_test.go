package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/unit/kind_tester"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestIndexComputesKindOnlyWhenRequested(t *testing.T) {
	directory := kind_tester.New(t).Module()
	store := t.TempDir()
	var alfaExtracted, alfaExternal, bravoExtracted, bravoExternal int
	alfa := kind_tester.Counting("alfa", &alfaExtracted, &alfaExternal)
	bravo := kind_tester.Counting("bravo", &bravoExtracted, &bravoExternal)
	first := index.Facts[*string](
		index.New(store, warm_forest.New(), directory, index.WithKinds(alfa)),
		alfa,
	)
	assert.Strings(
		t,
		[]string{"example/one", "example/two"},
		slices.Sorted(maps.Keys(first)),
	)
	assert.String(t, "example/one", *first["example/one"])
	assert.Integer(t, 2, alfaExtracted)
	assert.Integer(t, 0, bravoExtracted)
	index.Facts[*string](
		index.New(store, warm_forest.New(), directory, index.WithKinds(alfa)),
		alfa,
	)
	assert.Integer(t, 2, alfaExtracted)
	both := index.New(
		store,
		warm_forest.New(),
		directory,
		index.WithKinds(alfa, bravo),
	)
	assert.Integer(t, 2, len(index.Facts[*string](both, bravo)))
	assert.Integer(t, 2, alfaExtracted)
	assert.Integer(t, 2, bravoExtracted)
}

func TestIndexKeepsExternalsPerKind(t *testing.T) {
	directory := kind_tester.New(t).Module()
	store := t.TempDir()
	var extracted, external int
	alfa := kind_tester.Counting("alfa", &extracted, &external)
	w := index.New(store, warm_forest.New(), directory, index.WithKinds(alfa))
	var paths []string

	for _, p := range index.Externals[*string](w, alfa) {
		paths = append(paths, *p)
	}

	assert.True(t, slices.Contains(paths, "strings"))
	stored := external
	index.Externals[*string](
		index.New(store, warm_forest.New(), directory, index.WithKinds(alfa)),
		alfa,
	)
	assert.Integer(t, stored, external)
}

func TestIndexKeepsExternalWholeBehindItsImporter(t *testing.T) {
	directory := kind_tester.New(t).ImporterModule()
	names := kind_tester.ScopeNames("names")
	var encoding []string

	for _, p := range index.Externals[*string](
		index.New(t.TempDir(), warm_forest.New(), directory, index.WithKinds(names)),
		names,
	) {
		if fields := strings.Fields(*p); fields[0] == "encoding" {
			encoding = fields[1:]
		}
	}

	assert.True(t, slices.Contains(encoding, "TextMarshaler"))
}

func TestIndexReferencesNeedNoKind(t *testing.T) {
	directory := kind_tester.New(t).Module()
	r := index.New(t.TempDir(), warm_forest.New(), directory).References()
	assert.True(t, r.Has("example/two"))
}

func TestIndexExtractsSyntaxExternalsTransitively(t *testing.T) {
	directory := kind_tester.New(t).Module()
	store := t.TempDir()
	var external int
	alfa := kind_tester.CountingSyntax("alfa", &external)
	var paths []string
	var bare []string

	for _, p := range index.Externals[*string](
		index.New(store, warm_forest.New(), directory, index.WithKinds(alfa)),
		alfa,
	) {
		if strings.HasPrefix(*p, "!") {
			bare = append(bare, *p)
		}

		paths = append(paths, *p)
	}

	assert.True(t, slices.Contains(paths, "strings"))
	assert.True(t, slices.Contains(paths, "unicode/utf8"))
	assert.Strings(t, []string{"!unsafe"}, bare)
	stored := external
	index.Externals[*string](
		index.New(store, warm_forest.New(), directory, index.WithKinds(alfa)),
		alfa,
	)
	assert.Integer(t, stored, external)
}

func TestIndexRecomputesFactsForAnotherBuild(t *testing.T) {
	directory := kind_tester.New(t).Module()
	store := t.TempDir()
	var extracted, external int
	alfa := kind_tester.Counting("alfa", &extracted, &external)
	index.Facts[*string](
		index.New(store, warm_forest.New(), directory, index.WithKinds(alfa)).WithFingerprint(
			"first",
		),
		alfa,
	)
	assert.Integer(t, 2, extracted)
	index.Facts[*string](
		index.New(store, warm_forest.New(), directory, index.WithKinds(alfa)).WithFingerprint(
			"first",
		),
		alfa,
	)
	assert.Integer(t, 2, extracted)
	index.Facts[*string](
		index.New(store, warm_forest.New(), directory, index.WithKinds(alfa)).WithFingerprint(
			"second",
		),
		alfa,
	)
	assert.Integer(t, 4, extracted)
}

func TestIndexExtractsExternalsImportedOnlyByTests(t *testing.T) {
	directory := kind_tester.New(t).TestImportingModule()
	alfa := kind_tester.CountingSyntax("alfa", new(int))
	var paths []string

	for _, p := range index.Externals[*string](
		index.New(t.TempDir(), warm_forest.New(), directory, index.WithKinds(alfa)),
		alfa,
	) {
		paths = append(paths, *p)
	}

	assert.True(t, slices.Contains(paths, "container/list"))
	assert.True(t, slices.Contains(paths, "container/ring"))
}
