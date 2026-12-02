package backup_file

import (
	"fmt"
	"os"
)

func removeIfPresent(path string) error {
	if e := os.Remove(path); e != nil && !os.IsNotExist(e) {
		return fmt.Errorf("remove %s: %w", path, e)
	}

	return nil
}
