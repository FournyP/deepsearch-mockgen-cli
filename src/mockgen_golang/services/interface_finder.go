package services

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/FournyP/deepsearch-mockgen-cli/src/mockgen/models"
)

// InterfaceFinder walks a directory tree and parses every non-test Go file to
// collect its interface declarations. Unreadable or unparsable files fail the search.
type InterfaceFinder struct{}

func NewInterfaceFinder() *InterfaceFinder {
	return &InterfaceFinder{}
}

func (f *InterfaceFinder) Find(root string) ([]models.InterfaceDeclaration, error) {
	found := make([]models.InterfaceDeclaration, 0)
	var parseErrs []error

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !isSourceFile(info.Name()) {
			return nil
		}

		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			parseErrs = append(parseErrs, err)
			return nil
		}

		for _, name := range interfaceNames(file) {
			found = append(found, models.InterfaceDeclaration{Name: name, SourcePath: path})
		}
		return nil
	})
	if err := errors.Join(append(parseErrs, err)...); err != nil {
		return nil, err
	}

	sort.Slice(found, func(i, j int) bool {
		if found[i].Name != found[j].Name {
			return found[i].Name < found[j].Name
		}
		return found[i].SourcePath < found[j].SourcePath
	})

	return found, nil
}

func isSourceFile(name string) bool {
	return strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go")
}

func interfaceNames(file *ast.File) []string {
	var names []string
	for _, decl := range file.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range genDecl.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			if _, ok := typeSpec.Type.(*ast.InterfaceType); ok {
				names = append(names, typeSpec.Name.Name)
			}
		}
	}
	return names
}
