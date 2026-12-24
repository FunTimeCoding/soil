package seed_web_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"testing"
	"time"
)

func ThreeSeeds(
	t *testing.T,
	s *base.Server,
) {
	t.Helper()

	for _, name := range []string{"alfa", "bravo", "charlie"} {
		assert.NoError(
			t,
			s.Store.Store.UpsertSeed(
				t.Context(),
				name,
				join.Empty(name, soil.MarkdownExtension),
				name,
				name,
				time.Now(),
			),
		)
	}
}
