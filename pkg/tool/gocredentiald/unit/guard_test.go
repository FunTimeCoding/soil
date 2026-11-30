package unit

import (
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/unit/database_tester"
	"testing"
)

func TestGuard(t *testing.T) {
	v := base.New(t, database_tester.New(t).Write()).Served()
	v.VerifyBase(t)
	v.VerifyGuarded(t, "/api/entries?host=forge.example")
	v.VerifyGuarded(t, "/api/entries/00000000000000000000000000000000/password")
	v.VerifyModelContext(t)
}
