package mirror

func New(
	locator string,
	token string,
	branch string,
	directory string,
) *Mirror {
	return &Mirror{
		locator:   locator,
		token:     token,
		branch:    branch,
		directory: directory,
	}
}
