package service

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/external/repository_publisher"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/store"
	"time"
)

type Service struct {
	store      *store.Store
	guard      *peer.Guard
	publisher  *repository_publisher.Publisher
	clock      func() time.Time
	atlas      face.Client
	atlasGuard *peer.Guard
}
