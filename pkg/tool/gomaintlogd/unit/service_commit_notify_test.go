package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/web/authorization/actor"
	"github.com/funtimecoding/soil/pkg/web/authorization/known_user/model/user"
	"testing"
)

func TestCommittedAddNotifiesEvenWhenNameLookupFails(t *testing.T) {
	o := service_tester.New(t)
	assert.NoError(t, o.Mapper().Migrator().DropTable(user.Stub()))
	c := o.Notifier.Subscribe()
	defer o.Notifier.Unsubscribe(c)
	v := service_tester.Sample()
	v.Actor = *actor.NewUser("alfa-subject")
	assert.Error(t, o.Service.Add(t.Context(), v))
	assert.Signalled(t, c)
	count, e := o.Service.Count(t.Context())
	assert.NoError(t, e)
	assert.Integer(t, 1, count)
}
