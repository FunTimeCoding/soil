package vocabulary

import "os"

func readCached(home string) ([]byte, error) {
	return os.ReadFile(cachePath(home))
}
