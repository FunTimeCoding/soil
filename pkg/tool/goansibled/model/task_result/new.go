package task_result

func New(
	play string,
	task string,
	taskIdentifier string,
	notified bool,
	host string,
	status string,
	changed bool,
) *Result {
	return &Result{
		Play:           play,
		Task:           task,
		TaskIdentifier: taskIdentifier,
		Notified:       notified,
		Host:           host,
		Status:         status,
		Changed:        changed,
	}
}
