package unresolved

func New(
	instance string,
	dashboard string,
	panel string,
	reason string,
) *Unresolved {
	return &Unresolved{
		Instance:  instance,
		Dashboard: dashboard,
		Panel:     panel,
		Reason:    reason,
	}
}
