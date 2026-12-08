package state

func NewSummary(
	total int,
	loaded int,
	tabs []*State,
) *Summary {
	return &Summary{Total: total, Loaded: loaded, Tabs: tabs}
}
