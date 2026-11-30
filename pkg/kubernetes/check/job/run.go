package job

import (
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/face"
)

func Run(
	k face.KubernetesClient,
	trivy bool,
	lab bool,
	hub bool,
	wait bool,
) {
	if !trivy && !lab && !hub {
		trivy = true
		lab = true
		hub = true
	}

	if trivy {
		start(
			k,
			wait,
			constant.TrivyNamespace,
			constant.TrivyCron,
			constant.ManualJob,
		)
	}

	if lab {
		start(
			k,
			wait,
			constant.RenovateNamespace,
			constant.LabCron,
			constant.ManualLabJob,
		)
	}

	if hub {
		start(
			k,
			wait,
			constant.RenovateNamespace,
			constant.HubCron,
			constant.ManualHubJob,
		)
	}
}
