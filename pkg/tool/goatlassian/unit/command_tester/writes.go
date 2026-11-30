package command_tester

import "github.com/funtimecoding/soil/pkg/tool/goatlassian/constant"

func Writes() [][]string {
	return [][]string{
		{constant.JiraUsage, "delete-comment", "ALFA-1", "12"},
		{constant.JiraUsage, "delete-link", "12"},
		{constant.ConfluenceUsage, "delete-page", "12"},
		{constant.JiraUsage, "link-issues", "ALFA-1", "ALFA-2"},
		{constant.JiraUsage, "update-comment", "ALFA-1", "12", "bravo"},
	}
}
