package wdutil

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/system/constant"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"time"
)

func Check(x context.Context) {
	ticker := time.NewTicker(1 * time.Second)
	done := make(chan bool)
	go func() {
		past := constant.NotAvailable

		for {
			select {
			case <-done:
				return
			case t := <-ticker.C:
				r := collect(x)

				if past != r.Sequence {
					fmt.Printf(
						"%s change %s\n",
						t.Format(timeConstant.DateSecond),
						r.Sequence,
					)
				}

				past = r.Sequence
			}
		}
	}()
	<-x.Done()
	done <- true
}
