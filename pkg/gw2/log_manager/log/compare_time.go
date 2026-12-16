package log

func CompareTime(
	a *Log,
	b *Log,
) int {
	return a.Time.Compare(b.Time)
}
