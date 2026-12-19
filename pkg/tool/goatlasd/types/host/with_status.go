package host

func (p *Host) WithStatus(status *string) *Host {
	if status != nil {
		p.Status = *status
	}

	return p
}
