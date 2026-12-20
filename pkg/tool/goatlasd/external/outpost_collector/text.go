package outpost_collector

func text(v *string) string {
	if v == nil {
		return ""
	}

	return *v
}
