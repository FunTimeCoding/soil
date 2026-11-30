package system

func ReadFile(
	base string,
	name string,
) (string, error) {
	result, e := ReadBytes(base, name)

	return string(result), e
}
