package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/chat/face"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/unit/service_tester"
	"testing"
)

func TestFailingFirstRunAnswersItsFault(t *testing.T) {
	o := service_tester.New(t, service_tester.WithMonitor())
	s := o.Service()
	o.Mattermost.Failure = service_tester.Fault()
	e := s.RunMonitor(t.Context())
	assert.Error(t, e)
	assert.True(t, classify.Reportable(e))
}

func TestMattermostOutageAtRunIsLeftToGuard(t *testing.T) {
	o := service_tester.New(t, service_tester.WithMonitor())
	s := o.Service()
	o.Mattermost.Failure = unavailable.Format("mattermost maintenance")
	e := s.RunMonitor(t.Context())
	assert.Error(t, e)
	assert.False(t, classify.Reportable(e))
}

func TestRunInitializesOnceMattermostAnswers(t *testing.T) {
	m := service_tester.New(t).Mattermost
	s := service_tester.New(
		t,
		service_tester.WithMonitor(),
		service_tester.WithMattermost(
			func() face.MattermostClient { return m },
		),
	).Service()
	m.Failure = service_tester.Fault()
	assert.Error(t, s.RunMonitor(t.Context()))
	m.Failure = nil
	assert.NoError(t, s.RunMonitor(t.Context()))
	assert.NoError(t, s.RunMonitor(t.Context()))
	assert.Strings(t, []string{"Me", "Me", "Channel town-square"}, m.Calls())
}
