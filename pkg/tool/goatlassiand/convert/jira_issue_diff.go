package convert

import (
	atlassianConstant "github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func JiraIssueDiff(
	before *issue.Issue,
	after *issue.Issue,
	noDiff bool,
	customFields []string,
) *UpdateResult {
	result := &UpdateResult{Issue: JiraIssue(after)}

	if noDiff {
		return result
	}

	if before.Summary != after.Summary {
		result.Changes = append(
			result.Changes,
			FieldChange{
				Field: "Summary",
				Old:   before.Summary,
				New:   after.Summary,
			},
		)
	}

	if before.Description != after.Description {
		result.Changes = append(
			result.Changes,
			FieldChange{
				Field: "Description",
				Old:   before.Description,
				New:   after.Description,
			},
		)
	}

	if before.Status != after.Status {
		result.Changes = append(
			result.Changes,
			FieldChange{
				Field: "Status",
				Old:   before.Status,
				New:   after.Status,
			},
		)
	}

	if before.Priority != after.Priority {
		result.Changes = append(
			result.Changes,
			FieldChange{
				Field: "Priority",
				Old:   before.Priority,
				New:   after.Priority,
			},
		)
	}

	oldAssignee := assigneeName(before)
	newAssignee := assigneeName(after)

	if oldAssignee != newAssignee {
		result.Changes = append(
			result.Changes,
			FieldChange{
				Field: "Assignee",
				Old:   oldAssignee,
				New:   newAssignee,
			},
		)
	}

	oldLabels := join.CommaSpace(before.Labels)
	newLabels := join.CommaSpace(after.Labels)

	if oldLabels != newLabels {
		result.Changes = append(
			result.Changes,
			FieldChange{Field: "Labels", Old: oldLabels, New: newLabels},
		)
	}

	for _, name := range customFields {
		b := before.CustomValue(name)
		a := after.CustomValue(name)

		if b != a {
			if b == atlassianConstant.JiraNilValue || b == atlassianConstant.JiraUnknownValue {
				b = ""
			}

			result.Changes = append(
				result.Changes,
				FieldChange{Field: name, Old: b, New: a},
			)
		}
	}

	return result
}
