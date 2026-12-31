package gocertificate

func newListing() *Listing {
	return &Listing{
		Authorities: []*AuthoritySummary{},
		Requests:    []*RequestSummary{},
	}
}
