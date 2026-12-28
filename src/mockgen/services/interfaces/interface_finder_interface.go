package interfaces

import "github.com/FournyP/deepsearch-mockgen-cli/src/mockgen/models"

type InterfaceFinderInterface interface {
	// Find returns every interface declared under root, sorted by name then source path.
	// A glob without a slash in excludedPaths matches any file or directory name, others match paths relative to root.
	Find(root string, excludedPaths []string) ([]models.InterfaceDeclaration, error)
}
