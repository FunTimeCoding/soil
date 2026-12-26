package pattern

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/syntax_decoration"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/pattern/literals"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/pattern_site"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/result"
	"os"
	"path/filepath"
)

func (s *Service) introduceConstructorBody(
	v *view.View,
	directory string,
	packagePath string,
	name string,
	parameters []string,
	siteParameters bool,
	assignRest bool,
	out *change_sink.Sink,
) (*output.Results, *result.Constructor, error) {
	r := output.NewResults(directory)
	refuse := func(message string) (*output.Results, *result.Constructor, error) {
		r.AddConcern(
			concern.NewFile(constant.ConcernValidation, message, "", false),
		)

		return r, nil, nil
	}

	if siteParameters && len(parameters) > 0 {
		return refuse("parameters and site_parameters exclude each other")
	}

	all, set, e := v.DependentPackages(directory, packagePath)

	if e != nil {
		return nil, nil, e
	}

	declaration, p, f := symbol_locator.FindDeclaration(
		all,
		packagePath,
		name,
		"",
	)

	if f != nil {
		return refuse(f.Error())
	}

	named, structure := symbol_locator.NamedStruct(declaration)

	if structure == nil {
		return refuse(
			fmt.Sprintf("%s is not a struct type in %s", name, packagePath),
		)
	}

	if named.TypeParams().Len() > 0 {
		return refuse(
			fmt.Sprintf("%s is generic - write its constructor by hand", name),
		)
	}

	constructor, file, refusal := constructorHome(p, name)

	if refusal != "" {
		return refuse(refusal)
	}

	found := literals.Report(all, set, named, structure, packagePath)

	if siteParameters {
		parameters = siteIntersection(found.Sites)
	}

	chosen, g := constructorParameters(structure, parameters)

	if g != nil {
		return refuse(g.Error())
	}

	source, h := constructorSource(p.Types, name, constructor, chosen)

	if h != nil {
		return refuse(h.Error())
	}

	path := filepath.Join(filepath.Dir(p.GoFiles[0]), file)

	if _, i := os.Stat(path); i == nil {
		return refuse(fmt.Sprintf("%s already exists", path))
	}

	var names []string

	for _, v := range chosen {
		names = append(names, v.Name())
	}

	report := result.NewConstructor(
		name,
		constructor,
		system.RelativePath(directory, path),
		names,
	)
	report.Total = found.Total
	report.OwnPackage = found.OwnPackage
	report.Expected = found.Expected
	decorations := syntax_decoration.NewSet()
	contents := map[string][]byte{}
	var remaining []*pattern_site.Entry

	for _, site := range found.Sites {
		reason, j := rewriteSite(
			decorations,
			set,
			structure,
			site,
			chosen,
			packagePath,
			constructor,
			assignRest,
		)

		if j != nil {
			return nil, nil, j
		}

		if reason == "" {
			report.Rewritten++

			continue
		}

		entry, k := literals.Entry(
			directory,
			set,
			contents,
			site,
			fmt.Sprintf("%s - %s", site.Shape, reason),
		)

		if k != nil {
			return nil, nil, k
		}

		remaining = append(remaining, entry)
	}

	report.Remaining = literals.GroupEntries(remaining)
	out.Write(path, source)
	resolver := resolve.NewNames(all)

	for filename, decorated := range decorations.Files {
		if m := syntax_decoration.RestoreFile(
			resolver,
			decorations.PackagePaths[decorated],
			map[string]string{},
			decorated,
			filename,
			out,
		); m != nil {
			return nil, nil, m
		}
	}

	return r, report, nil
}
