package server

func number(v *int) int {
	if v == nil {
		return 0
	}

	return *v
}
