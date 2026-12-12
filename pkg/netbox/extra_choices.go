package netbox

func extraChoices(choices []string) [][]any {
	result := [][]any{}

	for _, v := range choices {
		result = append(result, []any{v, v})
	}

	return result
}
