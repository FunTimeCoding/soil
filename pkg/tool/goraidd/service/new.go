package service

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/store"
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/face"
	"time"
)

func New(
	s *store.Store,
	p face.Client,
	parserGuard *peer.Guard,
	logCachePath string,
	logPath string,
	elitePath string,
	outputPath string,
	clock func() time.Time,
	firstRaidDay time.Time,
	l *logger.Logger,
) *Service {
	return &Service{
		clock:        clock,
		firstRaidDay: firstRaidDay,
		enrichment:   make(chan struct{}, 1),
		report:       make(chan struct{}, 1),
		store:        s,
		parser:       p,
		parserGuard:  parserGuard,
		logger:       l,
		logCachePath: logCachePath,
		logPath:      logPath,
		elitePath:    elitePath,
		outputPath:   outputPath,
		unreadable:   map[string]time.Time{},
	}
}
