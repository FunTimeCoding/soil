package service

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/face"
	"time"
)

type Service struct {
	logPath  string
	raid     face.Client
	guard    *peer.Guard
	clock    func() time.Time
	logger   *logger.Logger
	refused  map[string]int64
	unzipped map[string]bool
}
