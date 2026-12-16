package alert

func CompareRecency(
	a *Alert,
	b *Alert,
) int {
	return b.Start.Compare(*a.Start)
}
