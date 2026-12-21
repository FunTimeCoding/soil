package profile

import (
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/profile/completion"
)

type Result struct {
	Always      []memory_record.Memory        `json:"always"`
	Relevant    []memory_record.SearchResult  `json:"relevant,omitempty"`
	Index       []memory_record.MemorySummary `json:"index"`
	Impressions []memory_record.Impression    `json:"impressions,omitempty"`
	Completions []*completion.Completion      `json:"completions,omitempty"`
	Notice      string                        `json:"notice,omitempty"`
	Text        string                        `json:"-"`
}
