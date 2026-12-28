package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/gitlab/unit/client_tester"
	"github.com/funtimecoding/soil/pkg/web"
	"net/http"
	"testing"
)

func TestPackageVersionsAsksNewestFirstAndKeepsExactName(t *testing.T) {
	var query string
	r := client_tester.New(
		t,
		func(m *http.ServeMux) {
			m.HandleFunc(
				"/api/v4/projects/7/packages",
				func(
					w http.ResponseWriter,
					q *http.Request,
				) {
					query = q.URL.Query().Encode()
					web.Encode(
						w,
						[]map[string]string{
							{"name": "alfa", "version": "0.2.0"},
							{"name": "alfa-extra", "version": "0.3.0"},
							{"name": "alfa", "version": "0.1.0"},
						},
					)
				},
			)
		},
	)
	result, e := r.Client.PackageVersions(t.Context(), 7, "alfa")
	assert.NoError(t, e)
	assert.Strings(t, []string{"0.2.0", "0.1.0"}, result)
	assert.String(
		t,
		"order_by=created_at&package_name=alfa&per_page=100&sort=desc",
		query,
	)
}
