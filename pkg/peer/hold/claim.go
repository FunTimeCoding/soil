package hold

func (h *Hold) Claim() {
	h.outages.Claim()
}
