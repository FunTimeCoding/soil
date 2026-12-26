package grafana_connection

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance/endpoint"

type Connection struct {
	endpoint.Endpoint `yaml:",inline"`
	Token             string            `yaml:"token"`
	Owned             bool              `yaml:"owned"`
	Dashboards        string            `yaml:"dashboards"`
	Folder            string            `yaml:"folder"`
	Datasources       map[string]string `yaml:"datasources"`
	Reads             map[string]string `yaml:"reads"`
}
