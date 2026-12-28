package document

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/metric"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/client/document_projection"
	"sync"
)

type Service struct {
	store       *store.Store
	summaries   *document_projection.Projection
	completions *document_projection.Projection
	metric      *metric.Metric
	counts      map[string]int
	mutex       sync.Mutex
}
