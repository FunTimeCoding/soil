package recording_indexer

import "context"

func (i *Indexer) Index(
	x context.Context,
	directory string,
	keyPath string,
) error {
	if e := x.Err(); e != nil {
		return e
	}

	i.Directories = append(i.Directories, directory)
	i.KeyPaths = append(i.KeyPaths, keyPath)

	return i.Failure
}
