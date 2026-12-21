//go:build local

package cross_encoder

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/external/cross_encoder"
	"testing"
)

func TestBgeCountsTableRowAndTokenLimit(t *testing.T) {
	t.Setenv(constant.RerankSequenceEnvironment, "512")
	r, e := cross_encoder.NewModel(constant.BgeRerankerBase)
	assert.NoError(t, e)

	defer errors.PanicClose(r)
	assert.Integer(t, 0, r.Count(""))
	assert.Integer(t, 23, r.Count(constant.FixtureTableRow))
	assert.Integer(t, 476, r.TokenLimit())
}

func TestGteCountsTableRowAndTokenLimit(t *testing.T) {
	t.Setenv(constant.RerankSequenceEnvironment, "1024")
	r, e := cross_encoder.NewModel(constant.GteRerankerModernBertBase)
	assert.NoError(t, e)

	defer errors.PanicClose(r)
	assert.Integer(t, 0, r.Count(""))
	assert.Integer(t, 29, r.Count(constant.FixtureTableRow))
	assert.Integer(t, 989, r.TokenLimit())
}
