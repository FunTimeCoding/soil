package grafana_connection

func New(dashboards string) *Connection {
	return &Connection{Dashboards: dashboards}
}
