package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/relational/types/result"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/unit/service_tester"
	"testing"
)

func TestStoreSizeReadsDatabaseSize(t *testing.T) {
	s := service_tester.New(t)
	s.Alfa().SeedResult(
		constant.DatabaseSizeQuery,
		result.New(nil, [][]any{{int64(7340032)}}),
	)
	v, e := s.Backup().StoreSize(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	assert.Any(t, int64(7340032), v)
}

func TestStoreSizeWithoutRowUnexpected(t *testing.T) {
	_, e := service_tester.New(t).Backup().StoreSize(t.Context(), "alfa")
	assert.True(t, unexpected.Is(e))
}

func TestStoreSizeOfOtherTypeUnexpected(t *testing.T) {
	s := service_tester.New(t)
	s.Alfa().SeedResult(
		constant.DatabaseSizeQuery,
		result.New(nil, [][]any{{"7340032"}}),
	)
	_, e := s.Backup().StoreSize(t.Context(), "alfa")
	assert.True(t, unexpected.Is(e))
}

func TestStoreSizeUnknownInstance(t *testing.T) {
	_, e := service_tester.New(t).Backup().StoreSize(t.Context(), "zulu")
	assert.True(t, not_found.Is(e))
}
