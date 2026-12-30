package unreconciled_application

import "time"

func New(
	cluster string,
	name string,
	createTime time.Time,
) *Application {
	return &Application{
		Cluster:    cluster,
		Name:       name,
		CreateTime: createTime,
	}
}
