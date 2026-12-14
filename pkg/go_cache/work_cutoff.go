package go_cache

import (
	"github.com/funtimecoding/soil/pkg/go_cache/constant"
	"time"
)

func (c *Cache) workCutoff(now time.Time) time.Time {
	result := now

	for _, p := range c.processes.Processes() {
		if p.Name == constant.ProcessName && p.Start.Before(result) {
			result = p.Start
		}
	}

	return result
}
