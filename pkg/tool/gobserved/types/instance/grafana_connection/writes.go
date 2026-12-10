package grafana_connection

func (c *Connection) Writes() bool {
	return c.Dashboards != ""
}
