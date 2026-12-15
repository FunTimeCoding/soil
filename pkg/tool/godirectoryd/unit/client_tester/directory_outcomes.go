package client_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/face"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/generated/client"
)

func DirectoryOutcomes(
	x context.Context,
	f face.Client,
) []string {
	var result []string
	record := func(
		v any,
		e error,
	) {
		result = append(result, outcomeText(v, e))
	}
	alfa := client.PostUserJSONRequestBody{
		Account:  "alfa",
		Name:     "Alfa",
		Surname:  "Bravo",
		Mail:     new("alfa@example.org"),
		Password: new("charlie"),
	}
	member := client.PostGroupNameMemberJSONRequestBody{Account: "alfa"}
	record(f.GetUser(x))
	record(f.GetUserAccount(x, "alfa"))
	record(f.PostUser(x, alfa))
	record(f.PostUser(x, alfa))
	record(f.GetUserAccount(x, "alfa"))
	record(
		f.PatchUserAccount(
			x,
			"alfa",
			client.PatchUserAccountJSONRequestBody{Name: new("Delta")},
		),
	)
	record(
		f.PatchUserAccount(
			x,
			"missing",
			client.PatchUserAccountJSONRequestBody{},
		),
	)
	record(
		f.PostUserAccountPassword(
			x,
			"alfa",
			client.PostUserAccountPasswordJSONRequestBody{Password: "echo"},
		),
	)
	record(
		f.PostUserAccountPassword(
			x,
			"missing",
			client.PostUserAccountPasswordJSONRequestBody{Password: "echo"},
		),
	)
	record(f.PostGroup(x, client.PostGroupJSONRequestBody{Name: "echo"}))
	record(f.PostGroup(x, client.PostGroupJSONRequestBody{Name: "echo"}))
	record(f.PostGroup(x, client.PostGroupJSONRequestBody{Name: "foxtrot"}))
	record(f.PostGroupNameMember(x, "echo", member))
	record(f.PostGroupNameMember(x, "echo", member))
	record(
		f.PostGroupNameMember(
			x,
			"echo",
			client.PostGroupNameMemberJSONRequestBody{Account: "missing"},
		),
	)
	record(f.PostGroupNameMember(x, "missing", member))
	record(f.GetGroup(x))
	record(f.DeleteGroupNameMemberAccount(x, "echo", "alfa"))
	record(f.DeleteGroupNameMemberAccount(x, "echo", "alfa"))
	record(f.DeleteGroupName(x, "foxtrot"))
	record(f.DeleteGroupName(x, "foxtrot"))
	record(f.DeleteUserAccount(x, "alfa"))
	record(f.DeleteUserAccount(x, "alfa"))
	record(f.GetUser(x))
	record(f.GetGroup(x))

	return result
}
