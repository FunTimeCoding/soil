package index

import (
	"crypto/sha256"
	"encoding/hex"
	"github.com/funtimecoding/soil/pkg/source/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"go/types"
	"golang.org/x/tools/go/packages"
	"sort"
)

func Fingerprint(
	loaded *packages.Package,
	fingerprints map[string]string,
) string {
	p := loaded.Types
	declarations := typeDeclarations(loaded)
	lines := []string{join.Space(constant.FingerprintPackageLine, p.Name())}
	scope := p.Scope()
	mentioned := make(map[string]bool)
	seen := make(map[types.Type]bool)

	for _, name := range scope.Names() {
		o := scope.Lookup(name)

		if !o.Exported() {
			continue
		}

		lines = append(lines, types.ObjectString(o, qualifier))
		mentionType(o.Type(), p, mentioned, seen)
		typeName, isTypeName := o.(*types.TypeName)

		if !isTypeName {
			continue
		}

		lines = append(lines, declarations[name]...)
		set := types.NewMethodSet(types.NewPointer(typeName.Type()))

		if _, isFace := typeName.Type().Underlying().(*types.Interface); isFace {
			set = types.NewMethodSet(typeName.Type())
		}

		for method := range set.Methods() {
			if f, okay := method.Obj().(*types.Func); okay && f.Exported() {
				lines = append(lines, join.Space(name, f.Name(), Signature(f)))
				mentionType(f.Type(), p, mentioned, seen)
			}
		}
	}

	for path := range mentioned {
		lines = append(lines, join.Space("mentions", path, fingerprints[path]))
	}

	sort.Strings(lines)
	h := sha256.New()

	for _, l := range lines {
		h.Write([]byte(l))
		h.Write([]byte{0})
	}

	return hex.EncodeToString(h.Sum(nil))
}
