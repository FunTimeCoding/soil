package show

import "time"

func New(
	load string,
	active string,
	result string,
	end time.Time,
) *Result {
	return &Result{
		LoadState:    load,
		ActiveState:  active,
		Result:       result,
		ExecMainExit: end,
	}
}
