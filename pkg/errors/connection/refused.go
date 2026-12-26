package connection

import "github.com/funtimecoding/soil/pkg/errors/constant"

func (f *Failure) Refused() bool {
	return f.Reason == constant.Refused
}
