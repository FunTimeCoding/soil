package system

func MustReadFileUnsafe(name string) string {
	return string(MustReadBytesUnsafe(name))
}
