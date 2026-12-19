package gomaintlog

import (
	"github.com/funtimecoding/soil/pkg/tool/gomaintlog/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/generated/client"
	"github.com/spf13/cobra"
)

func updateRequest(o *cobra.Command) client.UpdateEntryRequest {
	action, e := o.Flags().GetString(constant.ActionFlag)
	cobra.CheckErr(e)

	return client.UpdateEntryRequest{
		Action:      action,
		System:      passed(o, constant.SystemFlag),
		Service:     passed(o, constant.ServiceFlag),
		Description: passed(o, constant.DescriptionFlag),
	}
}
