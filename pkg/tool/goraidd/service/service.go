package service

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/store"
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/face"
	"sync"
	"time"
)

type Service struct {
	store        *store.Store
	parser       face.Client
	parserGuard  *peer.Guard
	logger       *logger.Logger
	logCachePath string
	logPath      string
	elitePath    string
	outputPath   string
	clock        func() time.Time
	firstRaidDay time.Time
	enrichment   chan struct{}
	report       chan struct{}
	generation   sync.Mutex
	unreadable   map[string]time.Time
}
