package result

func NewCalledMethod(
	name string,
	callers []*Caller,
) *CalledMethod {
	total := 0

	for _, c := range callers {
		total += c.Count
	}

	return &CalledMethod{Name: name, Total: total, Callers: callers}
}
