package service

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/external/repository_publisher"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/store"
	vault "github.com/funtimecoding/soil/pkg/tool/gosecretd/face"
	"time"
)

type Service struct {
	store          *store.Store
	clock          func() time.Time
	publisher      *repository_publisher.Publisher
	publisherGuard *peer.Guard
	atlas          face.Client
	atlasGuard     *peer.Guard
	vault          vault.Client
	vaultGuard     *peer.Guard
	vaultAuthority string
}
