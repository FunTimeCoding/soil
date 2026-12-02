package backup_file

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
)

func Check(
	x context.Context,
	path string,
) (int, error) {
	d := connection.NewForeignReading(path)
	defer errors.LogClose(d)
	var integrity string

	if e := d.QueryRowContext(
		x,
		constant.IntegrityCheckQuery,
	).Scan(&integrity); e != nil {
		return 0, fmt.Errorf("check integrity: %w", e)
	}

	if integrity != constant.IntegrityOkay {
		return 0, unexpected.Format(constant.IntegrityRefused, path, integrity)
	}

	var result int

	if f := d.QueryRowContext(
		x,
		constant.TableCountQuery,
	).Scan(&result); f != nil {
		return 0, fmt.Errorf("count tables: %w", f)
	}

	return result, nil
}
