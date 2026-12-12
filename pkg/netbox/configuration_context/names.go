package configuration_context

func names[T any, P interface {
	*T
	GetName() string
}](v []T) []string {
	result := []string{}

	for i := range v {
		result = append(result, P(&v[i]).GetName())
	}

	return result
}
