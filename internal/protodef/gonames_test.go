package protodef

import (
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
	"testing"
)

// TestGoNamesExist checks that the protocol package has every IO method and helper gonames.go names,
// so that renaming one cannot leave the generator looking for a name that is gone.
func TestGoNamesExist(t *testing.T) {
	p, err := load(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	reader := types.NewMethodSet(types.NewPointer(p.root.Scope().Lookup(goReader).Type()))
	exists := map[string]func(name string) bool{
		"io":     func(name string) bool { return reader.Lookup(p.root, name) != nil },
		"helper": func(name string) bool { return p.root.Scope().Lookup(name) != nil },
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "gonames.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	own, err := new(types.Config).Check("gonames", fset, []*ast.File{f}, nil)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, id := range own.Scope().Names() {
		c, ok := own.Scope().Lookup(id).(*types.Const)
		if !ok {
			continue
		}
		for prefix, has := range exists {
			if !strings.HasPrefix(id, prefix) {
				continue
			}
			n++
			if name := constant.StringVal(c.Val()); !has(name) {
				t.Errorf("%s: the protocol package has no %s", id, name)
			}
		}
	}
	if n == 0 {
		t.Error("no names found")
	}
}
