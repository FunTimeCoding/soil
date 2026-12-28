package service

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/face"
	"time"
)

func New(
	logPath string,
	raid face.Client,
	g *peer.Guard,
	clock func() time.Time,
	l *logger.Logger,
) *Service {
	return &Service{
		logPath:  logPath,
		raid:     raid,
		guard:    g,
		clock:    clock,
		logger:   l,
		refused:  map[string]int64{},
		unzipped: map[string]bool{},
	}
}
