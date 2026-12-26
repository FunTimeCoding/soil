package observer_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_check"
	"time"
)

func (o *Tester) Present(
	serial string,
	end time.Time,
	public bool,
	internal bool,
) *Tester {
	leaf := certificate_check.NewLink()
	leaf.Serial = serial
	leaf.End = end
	o.Check = certificate_check.NewCheck("alfa.example", 8443, "", "")
	o.Check.Chain = []*certificate_check.Link{leaf}
	o.Check.PublicVerified = public
	o.Check.InternalVerified = internal

	return o
}
