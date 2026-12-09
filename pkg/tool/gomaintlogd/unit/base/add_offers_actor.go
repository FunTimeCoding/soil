package base

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"strings"
)

func (s *Server) AddOffersActor() bool {
	s.t.Helper()

	for _, tool := range s.Tools().ListTools() {
		if tool.Name != constant.AddEntry {
			continue
		}

		schema, e := json.Marshal(tool.InputSchema)
		assert.FatalOnError(s.t, e)

		return strings.Contains(string(schema), `"actor"`)
	}

	s.t.Fatal("add tool missing")

	return false
}
