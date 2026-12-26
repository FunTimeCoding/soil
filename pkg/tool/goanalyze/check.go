package goanalyze

import (
	"github.com/funtimecoding/soil/pkg/lint/analyzer/anonymous_struct"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/call_format"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/constant_declaration"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/defer_close"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/error_answer"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/error_wrap_verb"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/expected_first"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/file_identity"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/forbidden_call"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/forbidden_import"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/forwarding_function"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/mock_embed"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/naming"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/nil_assertion"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/nil_dependency"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/omit_empty_zero"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/preposition_name"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/redundant_type_name"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/restricted_call"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/restricted_literal"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/root_context"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/route_guard"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/stray_comment"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/stray_constant"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/stray_variable"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/string_concatenation"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/string_constant"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/struct_literal"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/stub_constructor"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/test_article"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/tester_function"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/tester_receiver"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/type_receiver"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/unchecked_print_write"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/unclosed_resource"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/unguarded_peer"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/value_return"
	"github.com/funtimecoding/soil/pkg/lint/face"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"golang.org/x/tools/go/packages"
)

func check(
	p *packages.Package,
	results *output.Results,
	s *load_source.Source,
	comment bool,
	faces *face.Set,
	summaries *unclosed_resource.Summaries,
) {
	naming.Check(p, results, faces)
	preposition_name.Check(p, results, faces)
	forbidden_call.Check(p, results)
	restricted_call.Check(p, results)
	restricted_literal.Check(p, results)
	root_context.Check(p, results)
	route_guard.Check(p, results)
	error_answer.Check(p, results)
	forbidden_import.Check(p, results)
	string_concatenation.Check(p, results)
	string_constant.Check(p, results, s)
	expected_first.Check(p, results)
	struct_literal.Check(p, results, s)
	call_format.Check(p, results)
	defer_close.Check(p, results)
	error_wrap_verb.Check(p, results)
	omit_empty_zero.Check(p, results)
	file_identity.Check(p, results)
	type_receiver.Check(p, results)
	tester_receiver.Check(p, results)
	mock_embed.Check(p, results)
	tester_function.Check(p, results)
	test_article.Check(p, results)
	nil_assertion.Check(p, results)
	stub_constructor.Check(p, results)
	unchecked_print_write.Check(p, results)
	anonymous_struct.Check(p, results)
	value_return.Check(p, results, s)
	stray_variable.Check(p, results)
	stray_constant.Check(p, results)
	constant_declaration.Check(p, results)
	unclosed_resource.Check(p, results, summaries)
	nil_dependency.Check(p, results)
	forwarding_function.CheckDaemon(p, results)
	unguarded_peer.Check(p, results)
	redundant_type_name.Check(p, results)

	if comment {
		stray_comment.Check(p, results)
	}
}
