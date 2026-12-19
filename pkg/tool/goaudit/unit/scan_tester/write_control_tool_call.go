package scan_tester

import (
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func WriteControlToolCall(base string) {
	system.WriteFile(
		filepath.Join(
			base,
			"pkg/tool/goalfad/model_context/register_control.go",
		),
		[]byte(
			"package model_context\n\nfunc registerControl() {\n\tmodel_context.StatusTool()\n\tmodel_context.PauseTool()\n\tmodel_context.ResumeTool()\n}\n",
		),
		0644,
	)
}
