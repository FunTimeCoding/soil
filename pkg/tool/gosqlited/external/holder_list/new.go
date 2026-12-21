package holder_list

import (
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"os"
)

func New() *List {
	return &List{program: []string{constant.HolderProgram}, own: os.Getpid()}
}
