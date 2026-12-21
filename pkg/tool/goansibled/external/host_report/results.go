package host_report

import (
	"github.com/funtimecoding/soil/pkg/provision/types/host_result"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/ansible_event"
	"maps"
	"slices"
)

func Results(events []*ansible_event.Event) []*host_result.Result {
	latest := map[string]*host_result.Result{}

	for _, e := range events {
		for host, o := range e.Hosts {
			latest[host] = result(e.Kind, host, o)
		}
	}

	var hosts []*host_result.Result

	for _, host := range slices.Sorted(maps.Keys(latest)) {
		hosts = append(hosts, latest[host])
	}

	return hosts
}
