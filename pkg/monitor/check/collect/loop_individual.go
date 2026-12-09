package collect

import (
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system"
	"time"
)

func LoopIndividual(collectors []string) {
	console.Format("Commands: %s\n", join.Comma(collectors))
	lastRuns := make(map[string]*LastRun)
	tick(lastRuns, time.Now())
	ticker := time.NewTicker(1 * time.Second)
	done := make(chan bool)
	go func() {
		for {
			select {
			case <-done:
				return
			case t := <-ticker.C:
				tick(lastRuns, t)
			}
		}
	}()
	system.KillSignalBlock()
	done <- true
}
