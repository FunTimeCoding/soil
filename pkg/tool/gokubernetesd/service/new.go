package service

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/service_concern/concern"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/store"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/worker/forward_supervisor"
	"time"
)

func New(
	clusters map[string]*cluster_client.Client,
	guards map[string]*peer.Guard,
	s *store.Store,
	forwards *forward_supervisor.Supervisor,
	r face.Reporter,
	clock func() time.Time,
	argocdLocator string,
) *Service {
	unread := make(map[string]string, len(clusters))

	for name := range clusters {
		unread[name] = constant.ApplicationUnread
	}

	return &Service{
		clusters:        clusters,
		guards:          guards,
		store:           s,
		forwards:        forwards,
		reporter:        r,
		clock:           clock,
		argocdLocator:   argocdLocator,
		unreconciled:    map[string][]*concern.Concern{},
		uncheckedReason: unread,
	}
}
