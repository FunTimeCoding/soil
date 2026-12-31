package service

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/service_concern/concern_tracker"
	"github.com/funtimecoding/soil/pkg/service_concern/start_time_store"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/store"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/worker/forward_supervisor"
	"maps"
	"slices"
	"time"
)

func New(
	clusters map[string]*cluster_client.Client,
	guards map[string]*peer.Guard,
	s *store.Store,
	startTimeStore *start_time_store.Store,
	forwards *forward_supervisor.Supervisor,
	r face.Reporter,
	clock func() time.Time,
	argocdLocator string,
) *Service {
	page := ""

	if argocdLocator != "" {
		page = join.Empty(argocdLocator, constant.ApplicationListPath)
	}

	return &Service{
		clusters:       clusters,
		guards:         guards,
		store:          s,
		startTimeStore: startTimeStore,
		forwards:       forwards,
		reporter:       r,
		clock:          clock,
		argocdLocator:  argocdLocator,
		concernTracker: concern_tracker.New(
			clock,
			page,
			concern_tracker.WithKind(
				constant.UnreconciledApplication,
				constant.ApplicationConcernAge,
				slices.Sorted(maps.Keys(clusters))...,
			),
		),
	}
}
