package system

func MustReadFile(
	base string,
	name string,
) string {
	return string(MustReadBytes(base, name))
}
