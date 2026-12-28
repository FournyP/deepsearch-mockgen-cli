package services_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/FournyP/deepsearch-mockgen-cli/src/mockgen/models"
	"github.com/FournyP/deepsearch-mockgen-cli/src/mockgen_golang/services"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type WhenFindingInterfacesTestingSuite struct {
	sut *services.InterfaceFinder

	root string
}

func WhenFindingInterfacesBeforeEach(t *testing.T) *WhenFindingInterfacesTestingSuite {
	return &WhenFindingInterfacesTestingSuite{sut: services.NewInterfaceFinder(), root: t.TempDir()}
}

func (s *WhenFindingInterfacesTestingSuite) writeFile(t *testing.T, relativePath, content string) string {
	path := filepath.Join(s.root, relativePath)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

func TestWhenFindingInterfaces(t *testing.T) {
	t.Parallel()

	t.Run("Given a tree of Go files", func(t *testing.T) {
		t.Parallel()

		t.Run("Should collect every interface with its source file", func(t *testing.T) {
			t.Parallel()

			suite := WhenFindingInterfacesBeforeEach(t)
			first := suite.writeFile(t, "pkg/llm.go", "package pkg\ntype Saver interface{ Save() }\ntype Model struct{}\n")
			second := suite.writeFile(t, "pkg/sub/http.go", "package sub\ntype (\n\tHTTPClient interface{ Do() }\n\tReader interface{ Read() }\n)\n")

			found, err := suite.sut.Find(suite.root, nil)

			require.NoError(t, err)
			assert.Equal(t, []models.InterfaceDeclaration{
				{Name: "HTTPClient", SourcePath: second},
				{Name: "Reader", SourcePath: second},
				{Name: "Saver", SourcePath: first},
			}, found)
		})

		t.Run("Should skip test and non-Go files", func(t *testing.T) {
			t.Parallel()

			suite := WhenFindingInterfacesBeforeEach(t)
			suite.writeFile(t, "pkg/llm_test.go", "package pkg\ntype Tested interface{ T() }\n")
			suite.writeFile(t, "pkg/notes.txt", "type Text interface{}\n")

			found, err := suite.sut.Find(suite.root, nil)

			require.NoError(t, err)
			assert.Empty(t, found)
		})
	})

	t.Run("Given a file declaring type constraints and a generic interface", func(t *testing.T) {
		t.Parallel()

		t.Run("Should mark only the type constraints as constraints", func(t *testing.T) {
			t.Parallel()

			suite := WhenFindingInterfacesBeforeEach(t)
			path := suite.writeFile(t, "pkg/a.go", `package pkg
type Union interface{ ~int | ~string }
type Tilde interface{ ~int }
type Key interface{ comparable; Id() string }
type Store[K comparable] interface{ Get() K }
`)

			found, err := suite.sut.Find(suite.root, nil)

			require.NoError(t, err)
			assert.Equal(t, []models.InterfaceDeclaration{
				{Name: "Key", SourcePath: path, IsConstraint: true},
				{Name: "Store", SourcePath: path},
				{Name: "Tilde", SourcePath: path, IsConstraint: true},
				{Name: "Union", SourcePath: path, IsConstraint: true},
			}, found)
		})
	})

	t.Run("Given two packages declaring the same interface name", func(t *testing.T) {
		t.Parallel()

		t.Run("Should collect both declarations in source path order", func(t *testing.T) {
			t.Parallel()

			suite := WhenFindingInterfacesBeforeEach(t)
			// The walk visits a before a-b, the reverse of the path order.
			second := suite.writeFile(t, "a/saver.go", "package a\ntype Saver interface{ Save() }\n")
			first := suite.writeFile(t, "a-b/saver.go", "package b\ntype Saver interface{ Save() }\n")

			found, err := suite.sut.Find(suite.root, nil)

			require.NoError(t, err)
			assert.Equal(t, []models.InterfaceDeclaration{
				{Name: "Saver", SourcePath: first},
				{Name: "Saver", SourcePath: second},
			}, found)
		})
	})

	t.Run("Given excluded paths", func(t *testing.T) {
		t.Parallel()

		for name, testCase := range map[string]struct {
			pattern string
			kept    []string
		}{
			"Should skip files with a matching name at any depth":        {"*.gen.go", []string{"Api", "Root"}},
			"Should skip directories with a matching name at any depth":  {"clients", []string{"Root"}},
			"Should skip directories when the pattern ends with a slash": {"clients/", []string{"Root"}},
			"Should skip a path relative to the search directory":        {"http/clients/", []string{"Root"}},
			"Should keep a path that only matches from a sub directory":  {"clients/api.go", []string{"Api", "Gen", "Root"}},
			"Should keep the search directory when its own name matches": {"src", []string{"Api", "Gen", "Root"}},
		} {
			t.Run(name, func(t *testing.T) {
				t.Parallel()

				suite := WhenFindingInterfacesBeforeEach(t)
				suite.writeFile(t, "src/root.go", "package src\ntype Root interface{ R() }\n")
				suite.writeFile(t, "src/http/clients/api.go", "package clients\ntype Api interface{ A() }\n")
				suite.writeFile(t, "src/http/clients/api.gen.go", "package clients\ntype Gen interface{ G() }\n")

				found, err := suite.sut.Find(filepath.Join(suite.root, "src"), []string{testCase.pattern})

				require.NoError(t, err)
				names := make([]string, 0, len(found))
				for _, declaration := range found {
					names = append(names, declaration.Name)
				}
				assert.Equal(t, testCase.kept, names)
			})
		}

		t.Run("Should not fail on an excluded file that is unparsable", func(t *testing.T) {
			t.Parallel()

			suite := WhenFindingInterfacesBeforeEach(t)
			suite.writeFile(t, "testdata/broken.go", "not go\n")

			found, err := suite.sut.Find(suite.root, []string{"testdata"})

			require.NoError(t, err)
			assert.Empty(t, found)
		})
	})

	t.Run("Given a missing search directory", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a not found error", func(t *testing.T) {
			t.Parallel()

			suite := WhenFindingInterfacesBeforeEach(t)

			_, err := suite.sut.Find(filepath.Join(suite.root, "missing"), nil)

			assert.ErrorIs(t, err, os.ErrNotExist)
		})
	})

	t.Run("Given unparsable files", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an error naming every unparsable file", func(t *testing.T) {
			t.Parallel()

			suite := WhenFindingInterfacesBeforeEach(t)
			first := suite.writeFile(t, "pkg/a.go", "package pkg\ntype Broken interface{\n")
			second := suite.writeFile(t, "pkg/b.go", "not go\n")

			_, err := suite.sut.Find(suite.root, nil)

			assert.ErrorContains(t, err, first)
			assert.ErrorContains(t, err, second)
		})
	})
}
