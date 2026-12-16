package issue

import "cmp"

func CompareRank(
	a *Issue,
	b *Issue,
) int {
	return cmp.Compare(b.score, a.score)
}
