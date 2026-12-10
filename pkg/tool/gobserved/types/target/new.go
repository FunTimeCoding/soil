package target

func New(
	job string,
	namespace string,
) *Target {
	return &Target{Job: job, Namespace: namespace}
}
