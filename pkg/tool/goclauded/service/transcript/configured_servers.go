package transcript

import (
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/model_context_configuration"
)

func configuredServers(root string) map[string]bool {
	result := map[string]bool{}
	b, e := system.ReadBytes(root, constant.ModelContextServersFile)

	if e != nil {
		return result
	}

	var s model_context_configuration.Configuration

	if e := notation.DecodeBytes(b, &s); e != nil {
		return result
	}

	for name := range s.Servers {
		result[name] = true
	}

	return result
}
