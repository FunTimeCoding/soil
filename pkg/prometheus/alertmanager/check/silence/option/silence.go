package option

import "time"

type Silence struct {
	Notation bool
	All      bool
	Set      string
	Duration time.Duration
	Copyable bool
}
