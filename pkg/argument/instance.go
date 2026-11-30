package argument

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/spf13/pflag"
)

type Instance struct {
	identity *identity.Tool
	flags    *pflag.FlagSet
	recorder face.CommandRecorder
}
