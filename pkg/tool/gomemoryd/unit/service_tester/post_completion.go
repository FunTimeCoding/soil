package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/client"
)

func (o *Tester) PostCompletion(
	path string,
	completeTime string,
) {
	o.t.Helper()
	metadata := map[string][]string{"source_type": {"session-completion"}}

	if completeTime != "" {
		metadata[constant.CompleteTimeMetadata] = []string{completeTime}
	}

	_, e := o.Indexer.PostDocument(
		o.t.Context(),
		client.PostDocumentJSONRequestBody{
			Collection: "completions",
			Path:       path,
			Body:       path,
			Metadata:   &metadata,
		},
	)
	assert.FatalOnError(o.t, e)
}
