package restore_target

func New(
	key string,
	label string,
	confirm string,
) *Target {
	return &Target{Key: key, Label: label, Confirm: confirm}
}
