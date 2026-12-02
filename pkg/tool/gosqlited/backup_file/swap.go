package backup_file

import (
	"fmt"
	"os"
)

func swap(
	backup string,
	store string,
	staged string,
	wal bool,
) error {
	i, e := os.Stat(store)

	if e != nil {
		return fmt.Errorf("read store mode: %w", e)
	}

	if f := copyFile(backup, staged, i.Mode().Perm()); f != nil {
		return f
	}

	if wal {
		if g := setWal(staged); g != nil {
			return g
		}
	}

	if h := removeSidecars(store); h != nil {
		return h
	}

	if j := os.Rename(staged, store); j != nil {
		return fmt.Errorf("move restored store into place: %w", j)
	}

	return nil
}
