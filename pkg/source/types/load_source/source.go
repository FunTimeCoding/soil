package load_source

import (
	"go/ast"
	"sync"
)

type Source struct {
	lock    sync.Mutex
	overlay map[string][]byte
	parsed  map[string][]byte
	syntax  map[string]*ast.File
}
