package backup

func New(
	directory string,
	extension string,
) *Store {
	return &Store{directory: directory, extension: extension}
}
