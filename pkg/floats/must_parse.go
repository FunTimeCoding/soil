package floats

func MustParse(s string) float64 {
	result, e := Parse(s)

	if e != nil {
		panic(e)
	}

	return result
}
