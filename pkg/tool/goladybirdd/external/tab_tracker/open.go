package tab_tracker

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"strings"
)

func (m *Tracker) Open(host string) bool {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	for _, v := range m.hosts {
		if v == host ||
			strings.HasSuffix(host, join.Empty(stringsConstant.Dot, v)) ||
			strings.HasSuffix(v, join.Empty(stringsConstant.Dot, host)) {
			return true
		}
	}

	return false
}
