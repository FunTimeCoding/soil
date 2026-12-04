package break_file

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/markup"
	"github.com/funtimecoding/soil/pkg/tool/gobreak/constant"
	"os"
)

func Load(path string) *File {
	b, e := os.ReadFile(path)
	errors.PanicOnError(e)
	result := &File{}
	markup.MustDecode(string(b), result)

	for _, k := range result.Breaks {
		if k.Expect == "" {
			k.Expect = constant.StatusKilled
		}
	}

	return result
}
