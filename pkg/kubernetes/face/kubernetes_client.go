package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/filter"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/custom/certificate"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/custom/certificate_request"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/custom/gateway_listener"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/custom/gateway_route"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/cron_job"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/event"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/job"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/lease"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/namespace"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/node"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/pod"
	"io"
	batch "k8s.io/api/batch/v1"
	networking "k8s.io/api/networking/v1"
	"time"
)

type KubernetesClient interface {
	Address() string
	AutoCleanup() bool
	CertificateRequests(x context.Context) (
		[]certificate_request.CertificateRequest,
		error,
	)
	Certificates(x context.Context) ([]certificate.Certificate, error)
	Cluster() string
	GatewayListeners(x context.Context) ([]*gateway_listener.Listener, error)
	GatewayRoutes(x context.Context) ([]*gateway_route.Route, error)
	TriggerCronJob(
		x context.Context,
		namespace string,
		cron string,
		name string,
	) (*batch.Job, error)
	CronJob(
		x context.Context,
		namespace string,
		name string,
	) (*cron_job.Job, error)
	CronJobs(x context.Context, namespace string) ([]*cron_job.Job, error)
	DeleteCertificateRequest(
		x context.Context,
		namespace string,
		name string,
	) error
	DeleteEvent(x context.Context, f *filter.Filter) error
	DeleteEventSimple(x context.Context, v *event.Event) error
	DeleteJob(
		x context.Context,
		namespace string,
		name string,
	) error
	DeleteJobWatch(
		x context.Context,
		namespace string,
		name string,
	) error
	Events(
		x context.Context,
		f *filter.Filter,
		limit int,
		fieldSelector string,
	) ([]*event.Event, error)
	EventsSimple(
		x context.Context,
		normal bool,
		warning bool,
	) ([]*event.Event, error)
	Execute(
		x context.Context,
		stdout io.Writer,
		stderr io.Writer,
		namespace string,
		pod string,
		container string,
		command ...string,
	) error
	ExecuteSimple(
		x context.Context,
		namespace string,
		pod string,
		command ...string,
	) (string, string, error)
	ExecuteStandard(
		x context.Context,
		namespace string,
		pod string,
		container string,
		command ...string,
	) error
	Job(
		x context.Context,
		namespace string,
		name string,
	) (*job.Job, error)
	JobRunning(
		x context.Context,
		namespace string,
		name string,
	) (bool, error)
	Jobs(x context.Context, namespace string) ([]*job.Job, error)
	Lease(
		x context.Context,
		namespace string,
		name string,
	) (*lease.Lease, error)
	Log(
		x context.Context,
		namespace string,
		pod string,
		container string,
	) (string, error)
	MustTriggerCronJob(
		x context.Context,
		namespace string,
		cron string,
		name string,
	) *batch.Job
	MustCronJobs(x context.Context, namespace string) []*cron_job.Job
	MustDeleteEventSimple(x context.Context, v *event.Event)
	MustDeleteJobWatch(
		x context.Context,
		namespace string,
		name string,
	)
	MustEventsSimple(
		x context.Context,
		normal bool,
		warning bool,
	) []*event.Event
	MustJob(
		x context.Context,
		namespace string,
		name string,
	) *job.Job
	MustJobs(x context.Context, namespace string) []*job.Job
	MustLease(
		x context.Context,
		namespace string,
		name string,
	) *lease.Lease
	MustLog(
		x context.Context,
		namespace string,
		pod string,
		container string,
	) string
	MustNamespaces(x context.Context, f *filter.Filter) []*namespace.Namespace
	MustNodes(x context.Context) []*node.Node
	MustPods(x context.Context, f *filter.Filter) []*pod.Pod
	Namespaces(x context.Context, f *filter.Filter) ([]*namespace.Namespace, error)
	NetworkPolicy(
		x context.Context,
		namespace string,
		name string,
	) (*networking.NetworkPolicy, error)
	Nodes(x context.Context) ([]*node.Node, error)
	Pod(
		x context.Context,
		namespace string,
		name string,
	) (*pod.Pod, error)
	Pods(x context.Context, f *filter.Filter) ([]*pod.Pod, error)
	Reachable(x context.Context) error
	TriggerCertificateIssuance(
		x context.Context,
		namespace string,
		name string,
	) error
	UpdateNetworkPolicy(x context.Context, np *networking.NetworkPolicy) error
	Validate() error
	AwaitJob(
		x context.Context,
		namespace string,
		name string,
		limit time.Duration,
	) error
}
