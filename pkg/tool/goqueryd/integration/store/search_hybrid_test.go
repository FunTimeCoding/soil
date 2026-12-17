//go:build local

package store

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/integration/store_tester"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/search_option"
	"testing"
)

func TestHybridSearchReturnsResults(t *testing.T) {
	w := store_tester.New(t)
	s, o := w.Indexed()
	e := store_tester.EmbedPending(t.Context(), s, o)
	assert.FatalOnError(t, e)
	option := search_option.New("search pipeline", 10)
	results, e := s.SearchHybrid(option, w.QueryVector(o, option.Query))
	assert.FatalOnError(t, e)
	assert.Greater(t, 0, len(results))
}

func TestHybridSearchDiffersFromKeyword(t *testing.T) {
	w := store_tester.New(t)
	s, o := w.Indexed()
	e := store_tester.EmbedPending(t.Context(), s, o)
	assert.FatalOnError(t, e)
	keyword := s.MustSearchKeyword("context resolution", 5, "", false, nil)
	option := search_option.New("context resolution", 5)
	hybrid, e := s.SearchHybrid(option, w.QueryVector(o, option.Query))
	assert.FatalOnError(t, e)

	if len(keyword) > 1 && len(hybrid) > 1 {
		keywordFirst := keyword[0].FilePath
		hybridFirst := hybrid[0].FilePath
		keywordScore := keyword[0].Score
		hybridScore := hybrid[0].Score

		if keywordFirst == hybridFirst {
			assert.True(t, keywordScore != hybridScore)
		}
	}
}

func TestHybridSearchMetadataFilter(t *testing.T) {
	w := store_tester.New(t)
	s, o := w.Indexed()
	e := store_tester.EmbedPending(t.Context(), s, o)
	assert.FatalOnError(t, e)
	assert.FatalOnError(
		t,
		s.SetMetadata(
			"test",
			"alfa.md",
			map[string][]string{"scope": {"alfa"}},
		),
	)
	option := search_option.New("search pipeline", 10)
	option.Metadata = map[string]string{"scope": "alfa"}
	results, f := s.SearchHybrid(option, w.QueryVector(o, option.Query))
	assert.FatalOnError(t, f)
	assert.Greater(t, 0, len(results))

	for _, r := range results {
		assert.String(t, "alfa.md", r.Path)
	}
}
