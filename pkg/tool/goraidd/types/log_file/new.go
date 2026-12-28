package log_file

func New(
	name string,
	size int64,
) *File {
	return &File{Name: name, Size: size}
}
