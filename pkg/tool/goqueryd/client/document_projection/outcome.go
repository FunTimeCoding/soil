package document_projection

type Outcome struct {
	Pushed   int
	Current  int
	Swept    int
	Failures []error
	Complete bool
}
