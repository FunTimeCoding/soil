package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/chat/face"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/unit/service_tester"
	"testing"
)

func TestFailingFirstPollAnswersItsFault(t *testing.T) {
	o := service_tester.New(t, service_tester.WithMonitor())
	s := o.Service()
	o.Mattermost.Failure = service_tester.Fault()
	failures := s.PollMonitor(t.Context())
	assert.Count(t, 1, failures)
	assert.True(t, classify.Reportable(failures[0]))
}

func TestMattermostOutageAtPollIsLeftToGuard(t *testing.T) {
	o := service_tester.New(t, service_tester.WithMonitor())
	s := o.Service()
	o.Mattermost.Failure = unavailable.Format("mattermost maintenance")
	failures := s.PollMonitor(t.Context())
	assert.Count(t, 1, failures)
	assert.False(t, classify.Reportable(failures[0]))
}

func TestPollInitializesOnceMattermostAnswers(t *testing.T) {
	m := service_tester.New(t).Mattermost
	s := service_tester.New(
		t,
		service_tester.WithMonitor(),
		service_tester.WithMattermost(
			func() face.MattermostClient { return m },
		),
	).Service()
	m.Failure = service_tester.Fault()
	assert.Count(t, 1, s.PollMonitor(t.Context()))
	m.Failure = nil
	assert.Count(t, 0, s.PollMonitor(t.Context()))
	assert.Count(t, 0, s.PollMonitor(t.Context()))
	assert.Strings(
		t,
		[]string{"Me", "Me", "TeamChannel town-square"},
		m.Calls(),
	)
}
