package integers

func MustParse(s string) int {
	result, e := Parse(s)

	if e != nil {
		panic(e)
	}

	return result
}
