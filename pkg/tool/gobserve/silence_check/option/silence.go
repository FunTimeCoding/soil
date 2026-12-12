package option

import "time"

type Silence struct {
	Instance string
	Notation bool
	All      bool
	Set      string
	Duration time.Duration
	Copyable bool
}
