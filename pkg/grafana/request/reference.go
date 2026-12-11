package request

func (d *Datasource) Reference() string {
	if d.Identifier != "" {
		return d.Identifier
	}

	return d.Name
}
