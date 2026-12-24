package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/change"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/unit/service_tester"
	"testing"
)

func TestServiceNotifiesOnAdd(t *testing.T) {
	o := service_tester.New(t)
	c := o.Notifier.Subscribe()
	defer o.Notifier.Unsubscribe(c)
	assert.NoError(t, o.Service.Add(t.Context(), service_tester.Sample()))
	assert.Signalled(t, c)
}

func TestServiceNotifiesOnUpdateAndDelete(t *testing.T) {
	o := service_tester.New(t)
	s := o.Service
	v := service_tester.Sample()
	assert.NoError(t, s.Add(t.Context(), v))
	c := o.Notifier.Subscribe()
	defer o.Notifier.Unsubscribe(c)
	system := "bravo"
	h := change.New()
	h.System = &system
	result, e := s.Update(t.Context(), v.Identifier, h)
	assert.NoError(t, e)
	assert.String(t, system, result.System)
	assert.Signalled(t, c)
	assert.NoError(t, s.Delete(t.Context(), v.Identifier))
	assert.Signalled(t, c)
}

func TestServiceFailedWriteDoesNotNotify(t *testing.T) {
	o := service_tester.New(t)
	c := o.Notifier.Subscribe()
	defer o.Notifier.Unsubscribe(c)
	o.Close()
	assert.Error(t, o.Service.Add(t.Context(), service_tester.Sample()))
	assert.NotSignalled(t, c)
}
