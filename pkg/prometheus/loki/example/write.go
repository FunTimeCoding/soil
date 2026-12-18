package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/prometheus/loki"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"time"
)

func Write(x context.Context) {
	c := loki.NewEnvironment(true)
	defer c.Close()
	c.MustPush(x, map[string]string{"application": "example"}, "test message")
	end := time.Now()
	r, _ := c.MustQueryRange(
		x,
		`{application="example"}`,
		end.Add(-time.Hour),
		end,
		10,
	)

	for _, v := range r {
		console.Format(
			"%s %s\n",
			v.Time.Format(timeConstant.DateMinute),
			v.Text,
		)
	}
}
