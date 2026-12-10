package model_context

import (
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) register() {
	s.server.AddTool(
		mcp.NewTool(
			constant.Sync,
			mcp.WithDescription(
				"Pull the latest changes from the repository. Returns a filtered log of commits that touched salt states.",
			),
		),
		s.syncRepository,
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.Trigger,
			mcp.WithDescription(
				"Trigger a salt highstate. Set target to run on specific minions. Set update to pull latest code first. Set synchronous to wait for the result instead of returning immediately.",
			),
			mcp.WithString(
				constant.Target,
				mcp.Description(
					"Target minion pattern. Default: * (all minions).",
				),
			),
			mcp.WithBoolean(
				constant.Update,
				mcp.Description(
					"Pull latest code before running. Default: false.",
				),
			),
			mcp.WithBoolean(
				constant.Synchronous,
				mcp.Description(
					"Wait for the run to complete and return the result. Default: false.",
				),
			),
		),
		s.triggerRun,
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.Runs,
			mcp.WithDescription(
				"List recent salt highstate runs. Returns metadata without full output.",
			),
			mcp.WithNumber(
				constant.Limit,
				mcp.Description(
					"Maximum number of runs to return. Default: 20.",
				),
			),
		),
		s.runs,
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.Run,
			mcp.WithDescription(
				"Fetch a single salt highstate run by ID with full output.",
			),
			mcp.WithNumber(
				constant.Identifier,
				mcp.Required(),
				mcp.Description("Run ID."),
			),
		),
		s.getRun,
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.Minions,
			mcp.WithDescription("List connected salt minions."),
		),
		s.minions,
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.Keys,
			mcp.WithDescription(
				"List salt minion key status: accepted, pending, denied, rejected.",
			),
		),
		s.keys,
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.Jobs,
			mcp.WithDescription(
				"List the jobs the salt master remembers: function, arguments, target, start time and user. Use job with a job ID for each minion's result.",
			),
		),
		s.jobs,
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.Job,
			mcp.WithDescription(
				"Fetch one salt job by ID with the minions it reached and each minion's result.",
			),
			mcp.WithString(
				constant.Identifier,
				mcp.Required(),
				mcp.Description("Job ID, as execute or jobs return it."),
			),
		),
		s.getJob,
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.Execute,
			mcp.WithDescription(
				"Start a salt execution function on the minions matching target, without waiting. Any function runs, cmd.run included, and is not recorded among the runs. Returns the job ID; read the result with job.",
			),
			mcp.WithString(
				constant.Target,
				mcp.Required(),
				mcp.Description("Minion glob, e.g. web* or *."),
			),
			mcp.WithString(
				constant.Function,
				mcp.Required(),
				mcp.Description(
					"Salt function, e.g. test.ping or grains.items.",
				),
			),
			mcp.WithArray(
				constant.Arguments,
				mcp.WithStringItems(),
				mcp.Description("Positional arguments to the function."),
			),
		),
		s.execute,
	)
}
