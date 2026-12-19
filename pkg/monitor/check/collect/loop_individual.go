package collect

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"time"
)

func LoopIndividual(x context.Context, collectors []string) {
	console.Format("Commands: %s\n", join.Comma(collectors))
	lastRuns := make(map[string]*LastRun)
	tick(x, lastRuns, time.Now())
	ticker := time.NewTicker(1 * time.Second)
	done := make(chan bool)
	go func() {
		for {
			select {
			case <-done:
				return
			case t := <-ticker.C:
				tick(x, lastRuns, t)
			}
		}
	}()
	<-x.Done()
	done <- true
}
