// Package main deterministically splits fixed upstream Go declarations without
// changing their tokens, package/import identity, build constraints or bodies.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func fail(err error) {
	if err != nil {
		panic(err)
	}
}
func main() {
	source := flag.String("source", "", "fixed patched module")
	target := flag.String("destination", "", "fresh destination")
	namesFile := flag.String("packages", "", "import path/name JSON")
	flag.Parse()
	var names map[string]string
	b, e := os.ReadFile(*namesFile)
	fail(e)
	fail(json.Unmarshal(b, &names))
	fail(os.Mkdir(*target, 0755))
	rank := 0
	fail(filepath.WalkDir(*source, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(*source, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		out := filepath.Join(*target, rel)
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlink refused: %s", rel)
		}
		if d.IsDir() {
			return os.Mkdir(out, 0755)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return os.WriteFile(out, raw, 0644)
		}
		rank++
		return split(path, out, raw, names, rank)
	}))
}
func split(path, out string, raw []byte, names map[string]string, rank int) error {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, raw, parser.ParseComments)
	if err != nil {
		return err
	}
	imports := map[string]*ast.ImportSpec{}
	for _, im := range f.Imports {
		p, _ := strconv.Unquote(im.Path.Value)
		name := names[p]
		if im.Name != nil {
			name = im.Name.Name
		}
		if name == "" {
			return fmt.Errorf("unresolved import name: %s", p)
		}
		if name == "." || p == "C" {
			return fmt.Errorf("unsupported fixed import: %s", p)
		}
		imports[name] = im
	}
	prefix := string(raw[:fset.Position(f.Package).Offset]) + "package " + f.Name.Name + "\n"
	var chunk []ast.Decl
	index := 0
	emit := func(decls []ast.Decl) error {
		content, err := render(fset, f, decls, imports, prefix)
		if err != nil {
			return err
		}
		if bytes.Count(content, []byte("\n")) > 500 {
			return fmt.Errorf("declaration exceeds 500 lines: %s", path)
		}
		index++
		return os.WriteFile(splitName(out, index, rank), content, 0644)
	}
	for _, decl := range f.Decls {
		if g, ok := decl.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
			continue
		}
		next := append(append([]ast.Decl{}, chunk...), decl)
		content, err := render(fset, f, next, imports, prefix)
		if err != nil {
			return err
		}
		if bytes.Count(content, []byte("\n")) > 470 && len(chunk) > 0 {
			if err = emit(chunk); err != nil {
				return err
			}
			chunk = []ast.Decl{decl}
		} else {
			chunk = next
		}
	}
	if len(chunk) > 0 {
		return emit(chunk)
	}
	return os.WriteFile(out, raw, 0644)
}
func render(fset *token.FileSet, file *ast.File, decls []ast.Decl, imports map[string]*ast.ImportSpec, prefix string) ([]byte, error) {
	used := map[string]bool{}
	for _, d := range decls {
		ast.Inspect(d, func(n ast.Node) bool {
			if s, ok := n.(*ast.SelectorExpr); ok {
				if id, ok := s.X.(*ast.Ident); ok && id.Obj == nil {
					used[id.Name] = true
				}
			}
			return true
		})
	}
	var b bytes.Buffer
	b.WriteString(prefix)
	b.WriteString("\n")
	// Preserve original import order, aliases and side effects.
	var selected []*ast.ImportSpec
	for _, im := range file.Imports {
		for name, spec := range imports {
			if spec == im && (used[name] || name == "_") {
				selected = append(selected, im)
			}
		}
	}
	if len(selected) > 0 {
		b.WriteString("import (\n")
		for _, im := range selected {
			if im.Name != nil {
				b.WriteString(im.Name.Name)
				b.WriteByte(' ')
			}
			b.WriteString(im.Path.Value)
			b.WriteByte('\n')
		}
		b.WriteString(")\n\n")
	}
	for _, d := range decls {
		start, end := d.Pos(), d.End()
		switch n := d.(type) {
		case *ast.FuncDecl:
			if n.Doc != nil {
				start = n.Doc.Pos()
			}
		case *ast.GenDecl:
			if n.Doc != nil {
				start = n.Doc.Pos()
			}
		}
		var comments []*ast.CommentGroup
		for _, c := range file.Comments {
			if c.Pos() >= start && c.End() <= end {
				comments = append(comments, c)
			}
		}
		if err := format.Node(&b, fset, &printer.CommentedNode{Node: d, Comments: comments}); err != nil {
			return nil, err
		}
		b.WriteString("\n\n")
	}
	return format.Source(b.Bytes())
}
func splitName(path string, index, rank int) string {
	// Preserve the original lexical file/declaration initialization order.
	// Keep the original GOOS/GOARCH suffix at the end of the new basename.
	base := strings.TrimSuffix(filepath.Base(path), ".go")
	return filepath.Join(filepath.Dir(path), fmt.Sprintf("asd_%05d_%02d_%s.go", rank, index, base))
}
