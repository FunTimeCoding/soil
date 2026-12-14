package process

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system/types/process_entry"
	"github.com/shirou/gopsutil/v4/process"
	"time"
)

func (c *Client) Processes() []*process_entry.Entry {
	list, e := process.Processes()
	errors.PanicOnError(e)
	var result []*process_entry.Entry

	for _, p := range list {
		parent, f := p.Ppid()
		name, g := p.Name()
		start, h := p.CreateTime()

		if f != nil || g != nil || h != nil {
			continue
		}

		result = append(
			result,
			process_entry.New(p.Pid, parent, name, time.UnixMilli(start)),
		)
	}

	return result
}
