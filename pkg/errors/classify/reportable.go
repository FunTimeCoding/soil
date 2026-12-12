package classify

func Reportable(e error) bool {
	if Class(e) == "" && expected(e) {
		return false
	}

	return Answer(e).Captured
}
