package mirror

import "os"

func vacant(directory string) bool {
	entries, e := os.ReadDir(directory)

	if os.IsNotExist(e) {
		return true
	}

	return e == nil && len(entries) == 0
}
