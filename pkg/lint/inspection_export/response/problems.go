package response

type Problems struct {
	Problems []*Problem `xml:"problem"`
}
