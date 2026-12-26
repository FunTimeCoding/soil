package transcript

import (
	soilFace "github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/face"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/memory"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/search_index"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/session_cache"
	"time"
)

func New(
	s *store.Store,
	c face.ClaudeSource,
	cache *session_cache.Cache,
	memories *memory.Service,
	index *search_index.Index,
	harbor string,
	sources func() []string,
	exportPath string,
	coverageRoot string,
	home string,
	clock func() time.Time,
	l *logger.Logger,
	r soilFace.Reporter,
) *Service {
	return &Service{
		clock:        clock,
		store:        s,
		client:       c,
		cache:        cache,
		memory:       memories,
		index:        index,
		harbor:       harbor,
		sources:      sources,
		exportPath:   exportPath,
		coverageRoot: coverageRoot,
		home:         home,
		logger:       l,
		reporter:     r,
	}
}
