package projection_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/client/document_projection"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
)

func Note(
	path string,
	body string,
) *document_projection.Document {
	return document_projection.NewDocument(
		path,
		body,
		map[string][]string{
			"name":               {path},
			constant.Description: {"quasar notes"},
		},
	)
}
