package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/store_tester"
	"testing"
)

func TestSearchKeywordFindsDocument(t *testing.T) {
	s := store_tester.New(t, store_tester.WithSearchFixture())
	results := s.SearchKeyword("hybrid search pipeline", 10, "", false, nil)
	assert.Count(t, 1, results)
	assert.String(t, "Search Pipeline", results[0].Title)
}

func TestSearchKeywordRanking(t *testing.T) {
	s := store_tester.New(t, store_tester.WithSearchFixture())
	results := s.SearchKeyword("documents", 10, "", false, nil)
	assert.Greater(t, 0, results[0].Score)
	assert.Greater(t, 1, len(results))
}

func TestSearchKeywordCollectionFilter(t *testing.T) {
	s := store_tester.New(t)
	first := t.TempDir()
	second := t.TempDir()
	s.WriteFixture(first, "one.md", "# One\n\nUnique keyword aardvark.\n")
	s.WriteFixture(second, "two.md", "# Two\n\nUnique keyword aardvark.\n")
	s.AddCollection("first", first, constant.DefaultGlob)
	s.AddCollection("second", second, constant.DefaultGlob)
	s.Index("first")
	s.Index("second")
	all := s.SearchKeyword("aardvark", 10, "", false, nil)
	assert.Count(t, 2, all)
	filtered := s.SearchKeyword("aardvark", 10, "first", false, nil)
	assert.Count(t, 1, filtered)
	assert.String(t, "first", filtered[0].Collection)
}

func TestSearchKeywordVirtualPath(t *testing.T) {
	s := store_tester.New(t, store_tester.WithSearchFixture())
	results := s.SearchKeyword("hybrid search pipeline", 10, "", false, nil)
	assert.String(t, "qmd://test/alfa.md", results[0].VirtualPath)
}

func TestSearchKeywordNegation(t *testing.T) {
	s := store_tester.New(t, store_tester.WithSearchFixture())
	all := s.SearchKeyword("search documents", 10, "", false, nil)
	negated := s.SearchKeyword("search -pipeline", 10, "", false, nil)
	assert.Greater(t, len(negated), len(all))
}

func TestSearchKeywordQuotedPhrase(t *testing.T) {
	s := store_tester.New(t)
	directory := t.TempDir()
	s.WriteFixture(
		directory,
		"exact.md",
		"# Exact\n\nThe quick brown fox jumps over the lazy dog.\n",
	)
	s.WriteFixture(
		directory,
		"partial.md",
		"# Partial\n\nThe quick fox is brown and lazy.\n",
	)
	s.AddCollection("test", directory, constant.DefaultGlob)
	s.Index("test")
	results := s.SearchKeyword(`"quick brown fox"`, 10, "", false, nil)
	assert.Count(t, 1, results)
	assert.String(t, "Exact", results[0].Title)
}

func TestSearchKeywordMetadataFilter(t *testing.T) {
	s := store_tester.New(t)
	directory := t.TempDir()
	s.WriteFixture(directory, "plain.md", "# Plain\n\nKeyword quasar.\n")
	s.WriteFixture(directory, "scoped.md", "# Scoped\n\nKeyword quasar.\n")
	s.AddCollection("test", directory, constant.DefaultGlob)
	s.Index("test")
	s.SetMetadata("test", "scoped.md", map[string][]string{"scope": {"alfa"}})
	all := s.SearchKeyword("quasar", 10, "", false, nil)
	assert.Count(t, 2, all)
	filtered := s.SearchKeyword(
		"quasar",
		10,
		"",
		false,
		map[string]string{"scope": "alfa"},
	)
	assert.Count(t, 1, filtered)
	assert.String(t, "Scoped", filtered[0].Title)
}

func TestSearchKeywordMetadataNarrowsCandidates(t *testing.T) {
	s := store_tester.New(t)
	directory := t.TempDir()
	s.WriteFixture(
		directory,
		"noise.md",
		"# Noise\n\nquasar quasar quasar quasar quasar.\n",
	)
	s.WriteFixture(directory, "target.md", "# Target\n\nOne quasar only.\n")
	s.AddCollection("test", directory, constant.DefaultGlob)
	s.Index("test")
	s.SetMetadata("test", "target.md", map[string][]string{"scope": {"alfa"}})
	top := s.SearchKeyword("quasar", 1, "", false, nil)
	assert.Count(t, 1, top)
	assert.String(t, "Noise", top[0].Title)
	filtered := s.SearchKeyword(
		"quasar",
		1,
		"",
		false,
		map[string]string{"scope": "alfa"},
	)
	assert.Count(t, 1, filtered)
	assert.String(t, "Target", filtered[0].Title)
}

func TestSearchKeywordSourceTypeFilterDeferred(t *testing.T) {
	s := store_tester.New(t)
	directory := t.TempDir()
	s.WriteFixture(directory, "one.md", "# One\n\nKeyword quasar.\n")
	s.WriteFixture(directory, "two.md", "# Two\n\nKeyword quasar.\n")
	s.AddCollection("test", directory, constant.DefaultGlob)
	s.Index("test")
	s.SetMetadata(
		"test",
		"one.md",
		map[string][]string{constant.SourceType: {"memory"}},
	)
	results := s.SearchKeyword(
		"quasar",
		10,
		"",
		false,
		map[string]string{constant.SourceType: "memory"},
	)
	assert.Count(t, 2, results)
}
