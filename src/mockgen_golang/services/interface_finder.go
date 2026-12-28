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

		found = append(found, declaredInterfaces(file, path)...)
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

func declaredInterfaces(file *ast.File, filePath string) []models.InterfaceDeclaration {
	var declarations []models.InterfaceDeclaration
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
			if declared, ok := typeSpec.Type.(*ast.InterfaceType); ok {
				declarations = append(declarations, models.InterfaceDeclaration{
					Name:         typeSpec.Name.Name,
					SourcePath:   filePath,
					IsConstraint: isConstraint(declared),
				})
			}
		}
	}
	return declarations
}

func isConstraint(declared *ast.InterfaceType) bool {
	for _, field := range declared.Methods.List {
		switch embedded := field.Type.(type) {
		case *ast.UnaryExpr, *ast.BinaryExpr:
			return true
		case *ast.Ident:
			if len(field.Names) == 0 && embedded.Name == "comparable" {
				return true
			}
		}
	}
	return false
}
