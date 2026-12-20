package mock_client

func score(v *float64) float64 {
	if v == nil {
		return 0
	}

	return *v
}
