package reaper

import "context"

func (r *Reaper) Start(x context.Context) {
	go r.loop()
}
