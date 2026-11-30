package unit

import (
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/unit/base"
	"testing"
)

func TestGuard(t *testing.T) {
	v := base.New(t).Served()
	defer v.Close()
	v.VerifyBase(t)
	v.VerifyFavicon(t)
	v.VerifyOpen(t, constant.WhitelistPath)
	v.VerifyOpenPost(t, constant.KeepPath)
	v.VerifyOpenPost(t, constant.ReleasePath)
	v.VerifyModelContext(t)
}
