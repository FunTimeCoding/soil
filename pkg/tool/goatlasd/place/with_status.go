package place

func (p *Place) WithStatus(status *string) *Place {
	if status != nil {
		p.Status = *status
	}

	return p
}
