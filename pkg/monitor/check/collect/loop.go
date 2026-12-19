package collect

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"time"
)

func Loop(x context.Context, collectors []string) {
	console.Format("Commands: %s\n", join.Comma(collectors))
	loopCheck(x, time.Now(), collectors)
	ticker := time.NewTicker(5 * time.Minute)
	done := make(chan bool)
	go func() {
		for {
			select {
			case <-done:
				return
			case t := <-ticker.C:
				loopCheck(x, t, collectors)
			}
		}
	}()
	<-x.Done()
	done <- true
}
