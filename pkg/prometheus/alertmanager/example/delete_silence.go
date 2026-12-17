package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/tool/common"
)

func DeleteSilence(x context.Context) {
	a := argument.NewSimple("delete-silence")
	a.ParseSimple()
	c := common.Alertmanager()
	defer c.Close()
	c.MustDeleteSilence(x, a.RequiredPositional(0, "SILENCE_IDENTIFIER"))
}
