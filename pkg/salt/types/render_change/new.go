package render_change

func New(
	state string,
	minions []string,
) *Change {
	return &Change{State: state, Minions: minions}
}
