package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/change"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/web/authorization/actor"
	"testing"
	"time"
)

func TestServiceDeleteOfUnknownEntryIsNotFound(t *testing.T) {
	assert.True(t, not_found.Is(service_tester.New(t).Service.Delete(9999)))
}

func TestServiceRefusesEntryWithoutAction(t *testing.T) {
	o := service_tester.New(t)
	c := o.Notifier.Subscribe()
	defer o.Notifier.Unsubscribe(c)
	v := service_tester.Sample()
	v.Action = ""
	assert.True(t, validation.Is(o.Service.Add(v)))
	assert.NotSignalled(t, c)
}

func TestServiceStampsCreateTime(t *testing.T) {
	s := service_tester.New(t).Service
	v := service_tester.Sample()
	before := time.Now().Add(-time.Second)
	assert.FatalOnError(t, s.Add(v))
	stored, e := s.Entry(v.Identifier)
	assert.FatalOnError(t, e)
	assert.True(t, stored.CreateTime.After(before))
}

func TestServiceRefusesUpdateClearingAction(t *testing.T) {
	o := service_tester.New(t)
	s := o.Service
	v := service_tester.Sample()
	assert.FatalOnError(t, s.Add(v))
	c := o.Notifier.Subscribe()
	defer o.Notifier.Unsubscribe(c)
	empty := ""
	h := change.New()
	h.Action = &empty
	_, e := s.Update(v.Identifier, h)
	assert.True(t, validation.Is(e))
	assert.NotSignalled(t, c)
	stored, f := s.Entry(v.Identifier)
	assert.FatalOnError(t, f)
	assert.String(t, "restart", stored.Action)
}

func TestServiceUpdateKeepsWhoActed(t *testing.T) {
	o := service_tester.New(t)
	s := o.Service
	v := service_tester.Sample()
	assert.FatalOnError(t, s.Add(v))
	action := "reboot"
	h := change.New()
	h.Action = &action
	result, e := s.Update(v.Identifier, h)
	assert.FatalOnError(t, e)
	assert.Any(t, *actor.NewSession("alice"), result.Actor)
	assert.String(t, "alice", result.ActorName)
}

func TestServiceRefusesEntryWithoutWhoActed(t *testing.T) {
	s := service_tester.New(t).Service
	v := service_tester.Sample()
	v.Actor = *actor.NewNone()
	assert.True(t, validation.Is(s.Add(v)))
}
