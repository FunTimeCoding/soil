package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	kubernetesConstant "github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/unit/service_tester"
	"testing"
	"time"
)

func TestUnreconciledApplicationReportedAfterThirtyMinutes(t *testing.T) {
	o := service_tester.New(t)
	o.AddArgoApplication("alfa", "alfa", "Synced", "Healthy")
	o.AddArgoApplication("bravo", "bravo", "OutOfSync", "Degraded")
	s := o.Service()
	assert.Count(t, 0, s.RefreshApplications(t.Context()))
	o.Later = 29 * time.Minute
	r := s.ConcernTracker().Report()
	assert.Count(t, 0, r.Concerns)
	assert.Integer(t, 0, len(r.Unchecked))
	o.Later = 31 * time.Minute
	r = s.ConcernTracker().Report()
	assert.Count(t, 1, r.Concerns)
	c := r.Concerns[0]
	assert.String(t, "unreconciled_application", c.Kind)
	assert.String(t, "bravo", c.Subject)
	assert.String(t, "bravo: OutOfSync, Degraded", c.Reason)
	assert.String(t, "https://argocd.example/applications/argocd/bravo", c.Link)
	assert.String(t, "https://argocd.example/applications", r.Page)
}

func TestUnreconciledApplicationStates(t *testing.T) {
	o := service_tester.New(t)
	o.AddArgoApplication("alfa", "alfa", "Synced", "Suspended")
	o.AddArgoApplication("bravo", "bravo", "Synced", "Progressing")
	o.AddArgoApplication(
		"charlie",
		"charlie",
		kubernetesConstant.ArgocdStateUnknown,
		"Healthy",
	)
	o.AddArgoApplication("delta", "delta", "Synced", "Missing")
	o.AddArgoApplication("echo", "echo", "", "")
	s := o.Service()
	assert.Count(t, 0, s.RefreshApplications(t.Context()))
	o.Later = time.Hour
	var reasons []string

	for _, c := range s.ConcernTracker().Report().Concerns {
		reasons = append(reasons, c.Reason)
	}

	assert.Strings(
		t,
		[]string{
			"bravo: Progressing",
			"charlie: Unknown",
			"delta: Missing",
			"echo: Unknown, Unknown",
		},
		reasons,
	)
}

func TestUnreconciledApplicationsOldestFirst(t *testing.T) {
	o := service_tester.New(t)
	o.AddArgoApplication("bravo", "bravo", "OutOfSync", "Healthy")
	s := o.Service()
	assert.Count(t, 0, s.RefreshApplications(t.Context()))
	o.Later = 10 * time.Minute
	o.AddArgoApplication("alfa", "alfa", "OutOfSync", "Healthy")
	assert.Count(t, 0, s.RefreshApplications(t.Context()))
	o.Later = time.Hour
	r := s.ConcernTracker().Report()
	assert.Count(t, 2, r.Concerns)
	assert.String(t, "bravo", r.Concerns[0].Subject)
	assert.String(t, "alfa", r.Concerns[1].Subject)
}

func TestRestartPreservesApplicationStartTime(t *testing.T) {
	o := service_tester.New(t)
	o.AddArgoApplication("alfa", "alfa", "OutOfSync", "Healthy")
	assert.Count(t, 0, o.Service().RefreshApplications(t.Context()))
	o.Later = time.Hour
	s := o.RestartService()
	assert.Count(t, 0, s.RefreshApplications(t.Context()))
	r := s.ConcernTracker().Report()
	assert.Count(t, 1, r.Concerns)
	assert.True(t, time.Since(r.Concerns[0].StartTime) < time.Minute)
}

func TestReconciledApplicationResetsStartTime(t *testing.T) {
	o := service_tester.New(t)
	o.AddArgoApplication("alfa", "alfa", "OutOfSync", "Healthy")
	s := o.Service()
	assert.Count(t, 0, s.RefreshApplications(t.Context()))
	o.Later = time.Hour
	assert.Count(t, 1, s.ConcernTracker().Report().Concerns)
	o.ReplaceArgoApplication("alfa", "Synced", "Healthy")
	assert.Count(t, 0, s.RefreshApplications(t.Context()))
	assert.Count(t, 0, s.ConcernTracker().Report().Concerns)
	o.ReplaceArgoApplication("alfa", "OutOfSync", "Healthy")
	assert.Count(t, 0, s.RefreshApplications(t.Context()))
	assert.Count(t, 0, s.ConcernTracker().Report().Concerns)
	o.Later = 2 * time.Hour
	assert.Count(t, 1, s.ConcernTracker().Report().Concerns)
}

func TestApplicationsUncheckedBeforeFirstRead(t *testing.T) {
	r := service_tester.New(t).Service().ConcernTracker().Report()
	assert.Count(t, 0, r.Concerns)
	assert.String(
		t,
		"test: not read yet",
		r.Unchecked[constant.UnreconciledApplication],
	)
}

func TestOutagePreservesLastApplicationConcerns(t *testing.T) {
	o := service_tester.New(t)
	o.AddArgoApplication("alfa", "alfa", "OutOfSync", "Healthy")
	s := o.Service()
	assert.Count(t, 0, s.RefreshApplications(t.Context()))
	o.FailArgoApplications("refused")
	assert.Count(t, 1, s.RefreshApplications(t.Context()))
	o.Later = time.Hour
	r := s.ConcernTracker().Report()
	assert.Count(t, 1, r.Concerns)
	assert.StringContains(
		t,
		"test: ",
		r.Unchecked[constant.UnreconciledApplication],
	)
}

func TestClusterWithoutArgocdHasNoConcerns(t *testing.T) {
	o := service_tester.New(t)
	o.FailArgoApplications("the server could not find the requested resource")
	s := o.Service()
	assert.Count(t, 0, s.RefreshApplications(t.Context()))
	r := s.ConcernTracker().Report()
	assert.Count(t, 0, r.Concerns)
	assert.Integer(t, 0, len(r.Unchecked))
}
