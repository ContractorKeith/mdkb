package kb_test

import (
	"github.com/ContractorKeith/mdkb/internal/kb"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWalkConfinedReads(t *testing.T) {
	isolateRoundTest(t)
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "private.md")
	write(t, outside, "# OUTSIDE_SECRET_SENTINEL\n")
	write(t, filepath.Join(root, "safe.md"), "# Safe\n")
	if err := os.Symlink(outside, filepath.Join(root, "victim.md")); err != nil {
		t.Fatal(err)
	}
	notes, err := kb.Walk(root)
	if err != nil || len(notes) != 1 || notes[0].ID != "safe" {
		t.Fatalf("walk: %+v %v", notes, err)
	}
	info, err := kb.Info(root)
	if err != nil || info.NoteCount != 1 {
		t.Fatalf("info: %+v %v", info, err)
	}
}

func TestPackageReadsOnlyThroughPinnedRoot(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	banned := map[string]bool{"ReadFile": true, "Open": true, "OpenFile": true}
	fset := token.NewFileSet()
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if pkg, isIdent := sel.X.(*ast.Ident); isIdent && pkg.Name == "os" && banned[sel.Sel.Name] {
				t.Errorf("%s: os.%s bypasses the pinned root", fset.Position(sel.Pos()), sel.Sel.Name)
			}
			return true
		})
	}
}
