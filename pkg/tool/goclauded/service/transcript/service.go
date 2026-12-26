package transcript

import (
	soilFace "github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/domain/permission_report"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/domain/tool_coverage"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/face"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/memory"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/search_index"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/session_cache"
	"sync"
	"sync/atomic"
	"time"
)

type Service struct {
	store             *store.Store
	client            face.ClaudeSource
	cache             *session_cache.Cache
	memory            *memory.Service
	index             *search_index.Index
	harbor            string
	sources           func() []string
	exportPath        string
	coverageRoot      string
	home              string
	clock             func() time.Time
	logger            *logger.Logger
	reporter          soilFace.Reporter
	profileUnreadable atomic.Bool
	profilePersisted  atomic.Bool
	reports           sync.RWMutex
	heldCoverage      []*tool_coverage.Server
	heldPermissions   *permission_report.Report
}
