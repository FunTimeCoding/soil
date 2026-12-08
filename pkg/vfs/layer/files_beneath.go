package layer

import "path/filepath"

func (l *Layer) filesBeneath(directory string) []string {
	entries, e := l.ReadDirectory(directory)

	if e != nil {
		return nil
	}

	var result []string

	for _, entry := range entries {
		path := filepath.Join(directory, entry.Name())

		if entry.IsDir() {
			result = append(result, l.filesBeneath(path)...)

			continue
		}

		result = append(result, path)
	}

	return result
}
