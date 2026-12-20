package repository_publisher

import "github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"

func (p *Publisher) deliversSecret(r *record.Record) bool {
	return p.secretAuthority == r.Name
}
