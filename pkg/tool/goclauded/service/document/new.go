package document

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/metric"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/client/document_projection"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/face"
)

func New(
	s *store.Store,
	q face.Client,
	g *peer.Guard,
	m *metric.Metric,
) *Service {
	return &Service{
		store: s,
		summaries: document_projection.New(
			q,
			g,
			constant.SummaryCollection,
			constant.SummarySourceType,
		),
		completions: document_projection.New(
			q,
			g,
			constant.CompletionCollection,
			constant.CompletionSourceType,
		),
		metric: m,
		counts: map[string]int{},
	}
}
