package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/check/job"
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	kubernetesConstant "github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/example"
)

func main() {
	a := argument.NewSimple("kubernetes-job")
	a.Boolean(kubernetesConstant.TrivyArgument, false, "Run Trivy job")
	a.Boolean(kubernetesConstant.LabArgument, false, "Renovate GitLab")
	a.Boolean(kubernetesConstant.HubArgument, false, "Renovate GitHub")
	a.Boolean(argumentConstant.Wait, false, "Wait for job to complete")
	a.ParseSimple()
	job.Run(
		client.NewEnvironment(),
		a.GetBoolean(kubernetesConstant.TrivyArgument),
		a.GetBoolean(kubernetesConstant.LabArgument),
		a.GetBoolean(kubernetesConstant.HubArgument),
		a.GetBoolean(argumentConstant.Wait),
	)

	if false {
		example.Event()
		example.Pod()
		example.Namespace()
		example.Node()
	}
}
