package alert

func CompareStart(
	a *Alert,
	b *Alert,
) int {
	return a.Start.Compare(*b.Start)
}
