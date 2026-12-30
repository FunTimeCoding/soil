package token_file

func New(path string) *File {
	return &File{path: path}
}
