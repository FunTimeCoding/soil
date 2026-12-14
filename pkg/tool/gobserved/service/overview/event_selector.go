package overview

import (
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/prometheus/alertmanager/api/v2/models"
)

func eventSelector(labels models.LabelSet) (string, bool) {
	job := [2]string{prometheusConstant.JobLabel, constant.EventJob}
	namespace := [2]string{
		prometheusConstant.NamespaceLabel,
		labels[prometheusConstant.NamespaceLabel],
	}

	if pod := labels[prometheusConstant.PodLabel]; pod != "" {
		return selector(
			job,
			[2]string{constant.EventKindLabel, constant.PodKind},
			[2]string{constant.EventNameLabel, pod},
			namespace,
		), true
	}

	if d := labels[prometheusConstant.DeploymentLabel]; d != "" {
		return selector(
			job,
			[2]string{constant.EventKindLabel, constant.DeploymentKind},
			[2]string{constant.EventNameLabel, d},
			namespace,
		), true
	}

	if node := labels[prometheusConstant.NodeLabel]; node != "" {
		return selector(
			job,
			[2]string{constant.EventKindLabel, constant.NodeKind},
			[2]string{constant.EventNameLabel, node},
		), true
	}

	return "", false
}
