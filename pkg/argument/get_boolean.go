package argument

import "github.com/funtimecoding/soil/pkg/errors"

func (i *Instance) GetBoolean(name string) bool {
	v, e := i.flags.GetBool(name)
	errors.Panic(e)

	return v
}
