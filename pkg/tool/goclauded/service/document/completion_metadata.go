package document

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/completion"
	"time"
)

func completionMetadata(
	metadata map[string][]string,
	c *completion.Completion,
) map[string][]string {
	metadata[constant.CompletionCreateTimeMetadata] = []string{
		c.CreateTime.UTC().Format(time.RFC3339),
	}
	metadata[constant.CompletionTimeMetadata] = []string{
		c.CompleteTime.UTC().Format(time.RFC3339),
	}

	return metadata
}
