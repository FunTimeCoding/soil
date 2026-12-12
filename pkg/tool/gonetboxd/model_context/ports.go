package model_context

func ports(v []float64) []int32 {
	result := make([]int32, 0, len(v))

	for _, p := range v {
		result = append(result, int32(p))
	}

	return result
}
