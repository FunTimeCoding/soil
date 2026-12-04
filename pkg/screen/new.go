package screen

import "sync"

func New(
	rows int,
	columns int,
) *Screen {
	result := &Screen{rows: rows, columns: columns}
	result.changed = sync.NewCond(&result.mutex)
	result.clear()

	return result
}
