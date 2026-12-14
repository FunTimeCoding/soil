package overview

import (
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/prometheus/alertmanager/api/v2/models"
)

func lineSelector(labels models.LabelSet) (string, bool) {
	namespace := labels[prometheusConstant.NamespaceLabel]
	pod := labels[prometheusConstant.PodLabel]

	if namespace == "" || pod == "" {
		return "", false
	}

	pairs := [][2]string{
		{prometheusConstant.NamespaceLabel, namespace},
		{prometheusConstant.PodLabel, pod},
	}

	if c := labels[prometheusConstant.ContainerLabel]; c != "" {
		pairs = append(pairs, [2]string{prometheusConstant.ContainerLabel, c})
	}

	return selector(pairs...), true
}
