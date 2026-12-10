package state_reader

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"slices"
	"strings"
)

func parseRequisite(key string) (string, bool, bool) {
	base, incoming := strings.CutSuffix(key, constant.IncomingSuffix)
	base = strings.TrimSuffix(base, constant.AnySuffix)

	return base, incoming, slices.Contains(constant.Requisites, base)
}
