package removal

import (
	"os"
	"time"
)

func Stale(
	path string,
	cutoff time.Time,
) (int64, bool, error) {
	i, e := os.Lstat(path)

	if os.IsNotExist(e) {
		return 0, false, nil
	}

	if e != nil {
		return 0, false, e
	}

	if !i.ModTime().Before(cutoff) {
		return 0, false, nil
	}

	size := i.Size()

	if i.IsDir() {
		var f error

		if size, f = unlock(path); f != nil {
			return 0, false, f
		}
	}

	if g := os.RemoveAll(path); g != nil {
		return 0, false, g
	}

	return size, true, nil
}
