package protokoll

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The rule holds only while every line goes through it and its words are
// the code's own: nothing of Homes writes to the log itself, and what
// Printf, Fatalf and Errorf are given as the format is written out there,
// never put together from something that came in.
func TestEveryLineGoesByTheRule(t *testing.T) {
	zeilen := 0
	filepath.WalkDir("../..", func(p string, d fs.DirEntry, err error) error {
		slash := filepath.ToSlash(p)
		if err != nil || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") || strings.Contains(slash, "fake/") ||
			strings.Contains(slash, "cmd/homesdemo/") || filepath.Dir(slash) == "../../internal/protokoll" || !strings.Contains(slash, "/cmd/") && !strings.Contains(slash, "/internal/") {
			return err
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, p, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range f.Imports {
			if w, _ := strconv.Unquote(i.Path.Value); w == "log" || strings.HasPrefix(w, "log/") {
				t.Errorf("%s writes to the log itself: use protokoll.Printf", slash)
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			s, ok := c.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if id, ok := s.X.(*ast.Ident); !ok || id.Name != "protokoll" || s.Sel.Name != "Printf" && s.Sel.Name != "Fatalf" && s.Sel.Name != "Errorf" {
				return true
			}
			zeilen++
			if len(c.Args) == 0 || !geschrieben(c.Args[0]) {
				t.Errorf("%s: the words of a line are written out; what comes in is an argument", fset.Position(c.Pos()))
			}
			return true
		})
		return nil
	})
	if zeilen < 400 {
		t.Fatalf("only %d lines looked at", zeilen)
	}
}

// geschrieben is a string literal, or some put together.
func geschrieben(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.BasicLit:
		return e.Kind == token.STRING
	case *ast.BinaryExpr:
		return geschrieben(e.X) && geschrieben(e.Y)
	}
	return false
}
