package service

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/store"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/worker/forward_supervisor"
)

func New(
	clusters map[string]*cluster_client.Client,
	guards map[string]*peer.Guard,
	s *store.Store,
	forwards *forward_supervisor.Supervisor,
	r face.Reporter,
) *Service {
	return &Service{
		clusters: clusters,
		guards:   guards,
		store:    s,
		forwards: forwards,
		reporter: r,
	}
}
