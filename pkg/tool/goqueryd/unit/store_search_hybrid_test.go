package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/domain/content_hash"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/search_option"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/store_tester"
	"testing"
)

func TestSearchHybridFusesKeywordAndVectorResults(t *testing.T) {
	s := store_tester.New(t)
	d := t.TempDir()
	s.WriteFixture(d, "alfa.md", "# Alfa\n\nzulu appears here.\n")
	s.WriteFixture(d, "bravo.md", "# Bravo\n\nnothing to match.\n")
	s.AddCollection("test", d, constant.DefaultGlob)
	s.Index("test")
	now := "2024-01-01T00:00:00Z"
	s.InsertEmbedding(
		content_hash.Sum("# Alfa\n\nzulu appears here.\n"),
		0,
		0,
		[]float32{0, 1},
		now,
	)
	s.InsertEmbedding(
		content_hash.Sum("# Bravo\n\nnothing to match.\n"),
		0,
		0,
		[]float32{1, 0},
		now,
	)
	results, e := s.SearchHybrid(
		t.Context(),
		search_option.New("zulu", 10),
		[]float32{1, 0},
	)
	assert.NoError(t, e)
	var paths []string

	for _, r := range results {
		paths = append(paths, r.Path)
	}

	assert.Strings(t, []string{"alfa.md", "bravo.md"}, paths)
}
