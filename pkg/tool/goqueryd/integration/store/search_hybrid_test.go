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
	e := store_tester.EmbedPending(t.Context(), s.Store, o)
	assert.NoError(t, e)
	option := search_option.New("search pipeline", 10)
	results, e := s.SearchHybrid(
		t.Context(),
		option,
		w.QueryVector(o, option.Query),
	)
	assert.NoError(t, e)
	assert.Greater(t, 0, len(results))
}

func TestHybridSearchDiffersFromKeyword(t *testing.T) {
	w := store_tester.New(t)
	s, o := w.Indexed()
	e := store_tester.EmbedPending(t.Context(), s.Store, o)
	assert.NoError(t, e)
	keyword := s.SearchKeyword("context resolution", 5, "", false, nil)
	option := search_option.New("context resolution", 5)
	hybrid, e := s.SearchHybrid(
		t.Context(),
		option,
		w.QueryVector(o, option.Query),
	)
	assert.NoError(t, e)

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
	e := store_tester.EmbedPending(t.Context(), s.Store, o)
	assert.NoError(t, e)
	s.SetMetadata("test", "alfa.md", map[string][]string{"scope": {"alfa"}})
	option := search_option.New("search pipeline", 10)
	option.Metadata = map[string]string{"scope": "alfa"}
	results, f := s.SearchHybrid(
		t.Context(),
		option,
		w.QueryVector(o, option.Query),
	)
	assert.NoError(t, f)
	assert.Greater(t, 0, len(results))

	for _, r := range results {
		assert.String(t, "alfa.md", r.Path)
	}
}
