package service

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/metric"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/store"
	queryFace "github.com/funtimecoding/soil/pkg/tool/goqueryd/face"
	"time"
)

func New(
	s *store.Store,
	q queryFace.Client,
	g *peer.Guard,
	m *metric.Metric,
	hiddenTag string,
	referenceRoot string,
	home string,
	clock func() time.Time,
	r face.Reporter,
) *Service {
	return &Service{
		reporter:      r,
		store:         s,
		query:         q,
		guard:         g,
		metric:        m,
		hiddenTag:     hiddenTag,
		referenceRoot: referenceRoot,
		home:          home,
		clock:         clock,
	}
}
