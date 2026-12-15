package history_tester

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
)

func Active(fingerprint string) *alert.Alert {
	result := alert.NewBasic(
		fingerprint,
		"HypervisorUnreachable",
		constant.WarningSeverity,
		"",
	)
	result.State = constant.ActiveState

	return result
}
