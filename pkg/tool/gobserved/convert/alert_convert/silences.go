package alert_convert

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
)

func Silences(v []*silence.Silence) []server.Silence {
	result := []server.Silence{}

	for _, s := range v {
		result = append(result, Silence(s))
	}

	return result
}
