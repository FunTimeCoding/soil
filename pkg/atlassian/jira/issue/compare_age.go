package issue

import "time"

func CompareAge(
	a *Issue,
	b *Issue,
) int {
	return time.Time(a.Raw.Fields.Created).Compare(
		time.Time(b.Raw.Fields.Created),
	)
}
