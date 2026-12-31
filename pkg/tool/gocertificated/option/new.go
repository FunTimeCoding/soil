package option

import "time"

func New() *Certificate {
	return &Certificate{Clock: time.Now}
}
