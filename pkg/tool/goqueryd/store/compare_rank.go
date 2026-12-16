package store

import (
	"cmp"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/result"
)

func compareRank(
	a result.Ranked,
	b result.Ranked,
) int {
	return cmp.Compare(b.Score, a.Score)
}
