package backup_file

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
)

func setWal(path string) error {
	d := connection.NewForeignChecked(path)

	if _, e := d.Exec(constant.JournalWalStatement); e != nil {
		return fmt.Errorf("set journal mode: %w", e)
	}

	return d.Close()
}
