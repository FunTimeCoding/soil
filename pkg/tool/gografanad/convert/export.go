package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/gografanad/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/types/exported"
)

func Export(v *exported.Exported) server.Export {
	result := server.Export{File: v.File, Dropped: []string{}}
	result.Dropped = append(result.Dropped, v.Dropped...)

	return result
}
