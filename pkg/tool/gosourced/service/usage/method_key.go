package usage

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/named_type"
	"go/types"
)

func methodKey(
	n *types.Named,
	method string,
) string {
	return join.Empty(named_type.Qualified(n), constant.MemberSeparator, method)
}
