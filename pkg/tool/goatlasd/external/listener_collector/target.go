package listener_collector

import (
	"github.com/funtimecoding/soil/pkg/kubernetes/types/custom/gateway_listener"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/custom/gateway_route"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"slices"
	"strings"
)

func Target(
	l *gateway_listener.Listener,
	routes []*gateway_route.Route,
) string {
	parent, wildcard := strings.CutPrefix(l.Host, constant.WildcardPrefix)

	if !wildcard {
		return l.Host
	}

	var names []string

	for _, r := range routes {
		if !r.Attached(l.Namespace, l.Gateway, l.Name) {
			continue
		}

		for _, h := range r.Hosts {
			label, domain, _ := strings.Cut(h, stringsConstant.Dot)

			if domain == parent && label != "*" {
				names = append(names, h)
			}
		}
	}

	if len(names) == 0 {
		return ""
	}

	return slices.Min(names)
}
