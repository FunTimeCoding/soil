package service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/external/terraform_plan"
)

func Plan() *terraform_plan.Plan {
	result, e := terraform_plan.Decode([]byte(constant.FixturePlan))
	errors.Panic(e)

	return result
}
