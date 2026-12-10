package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/exported"
)

func Export(v *exported.Exported) server.Export {
	result := server.Export{File: v.File, Dropped: []string{}}
	result.Dropped = append(result.Dropped, v.Dropped...)

	return result
}
