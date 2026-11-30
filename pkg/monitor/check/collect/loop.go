package collect

import (
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system"
	"time"
)

func Loop(collectors []string) {
	console.Format("Commands: %s\n", join.Comma(collectors))
	loopCheck(time.Now(), collectors)
	ticker := time.NewTicker(5 * time.Minute)
	done := make(chan bool)
	go func() {
		for {
			select {
			case <-done:
				return
			case t := <-ticker.C:
				loopCheck(t, collectors)
			}
		}
	}()
	system.KillSignalBlock()
	done <- true
}
